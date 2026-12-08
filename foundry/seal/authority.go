package seal

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"time"

	"dintal.io/ontology/fact"
)

// ErrStaleRevision is returned when a signed revision header does not advance
// the semantic_refs row it targets. The HTTP layer maps it to
// 409 CONFLICT_STALE_REVISION (03-ux-and-ax §2.1).
var ErrStaleRevision = errors.New("seal: stale revision")

// Signer holds the Ed25519 key that signs releases, audit events and revision
// headers. Key identity is always derived from the public key so two hosts
// loading the same key material agree on ed25519_key_id.
type Signer struct {
	priv ed25519.PrivateKey
}

// NewSigner wraps in-memory key material. Production keys come from
// LoadSigner so that file permissions are enforced.
func NewSigner(priv ed25519.PrivateKey) (*Signer, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("seal: private key is %d bytes, want %d", len(priv), ed25519.PrivateKeySize)
	}
	return &Signer{priv: priv}, nil
}

// LoadSigner reads an Ed25519 private key from disk. It refuses symlinks and
// any file that grants group or other access: a key readable by another user
// is treated as compromised and the process must not start (T01 negative gate).
func LoadSigner(path string) (*Signer, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("seal: stat key file: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("seal: key file %s is a symlink; refusing to follow", path)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("seal: key file %s is not a regular file", path)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return nil, fmt.Errorf("seal: key file %s permission %04o is too permissive; want 0600 with no group or other access", path, perm)
	} else if perm&0o400 == 0 {
		return nil, fmt.Errorf("seal: key file %s permission %04o is not owner-readable", path, perm)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("seal: read key file: %w", err)
	}
	priv, err := parsePrivateKey(raw)
	if err != nil {
		return nil, fmt.Errorf("seal: key file %s: %w", path, err)
	}
	return NewSigner(priv)
}

func parsePrivateKey(raw []byte) (ed25519.PrivateKey, error) {
	trimmed := bytes.TrimSpace(raw)
	if bytes.HasPrefix(trimmed, []byte("-----BEGIN")) {
		block, _ := pem.Decode(trimmed)
		if block == nil {
			return nil, errors.New("unreadable PEM block")
		}
		if block.Type != "PRIVATE KEY" {
			return nil, fmt.Errorf("unsupported PEM block %q; want PRIVATE KEY (PKCS#8)", block.Type)
		}
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse PKCS#8: %w", err)
		}
		priv, ok := parsed.(ed25519.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("PKCS#8 key is %T, want ed25519.PrivateKey", parsed)
		}
		return priv, nil
	}
	switch len(trimmed) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(trimmed), nil
	case ed25519.PrivateKeySize:
		priv := ed25519.PrivateKey(trimmed)
		if !bytes.Equal(ed25519.NewKeyFromSeed(priv.Seed()), priv) {
			return nil, errors.New("64-byte key is not a consistent seed/public-key pair")
		}
		return priv, nil
	default:
		return nil, fmt.Errorf("key is %d bytes; want a PKCS#8 PEM block, a %d-byte seed or a %d-byte private key", len(trimmed), ed25519.SeedSize, ed25519.PrivateKeySize)
	}
}

// KeyID returns "ed25519:<32 hex chars>", a fingerprint of the public key.
func (s *Signer) KeyID() string { return KeyIDFor(s.PublicKey()) }

// PublicKey returns the verification key corresponding to this signer.
func (s *Signer) PublicKey() ed25519.PublicKey { return s.priv.Public().(ed25519.PublicKey) }

// KeyIDFor derives the stable key identifier for any Ed25519 public key.
func KeyIDFor(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return "ed25519:" + hex.EncodeToString(sum[:16])
}

// Sign returns the base64url (unpadded) Ed25519 signature of payload.
func (s *Signer) Sign(payload []byte) (string, error) {
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.priv, payload)), nil
}

// Verify checks a base64url signature against pub.
func Verify(pub ed25519.PublicKey, payload []byte, signature string) error {
	raw, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("seal: decode signature: %w", err)
	}
	if len(raw) != ed25519.SignatureSize {
		return fmt.Errorf("seal: signature is %d bytes, want %d", len(raw), ed25519.SignatureSize)
	}
	if !ed25519.Verify(pub, payload, raw) {
		return errors.New("seal: signature verification failed")
	}
	return nil
}

// Verify checks a signature produced by this signer.
func (s *Signer) Verify(payload []byte, signature string) error {
	return Verify(s.PublicKey(), payload, signature)
}

// RevisionHeader is the monotonic anti-rollback header for a semantic_refs row.
// semantic_refs enforces the same rule in SQL with
// UPDATE ... WHERE revision = $expected, so a replayed header loses the race.
type RevisionHeader struct {
	Scope     string    `json:"scope"`
	RefName   string    `json:"ref_name"`
	TargetID  string    `json:"target_id"`
	Revision  int64     `json:"revision"`
	UpdatedBy string    `json:"updated_by"`
	IssuedAt  time.Time `json:"issued_at"`
}

// Validate rejects any header that does not advance the currently stored
// revision by exactly one.
func (h RevisionHeader) Validate(currentRevision int64) error {
	if h.Revision != currentRevision+1 {
		return fmt.Errorf("%w: header revision %d, stored revision %d", ErrStaleRevision, h.Revision, currentRevision)
	}
	return nil
}

// SignedRevision is a RevisionHeader plus the key that signed it.
type SignedRevision struct {
	Header RevisionHeader `json:"header"`
	KeyID  string         `json:"key_id"`
	Sig    string         `json:"sig"`
}

func (sr SignedRevision) payload() ([]byte, error) {
	header := sr.Header
	header.IssuedAt = header.IssuedAt.UTC()
	return fact.CanonicalizeJSON(struct {
		Header RevisionHeader `json:"header"`
		KeyID  string         `json:"key_id"`
	}{Header: header, KeyID: sr.KeyID})
}

// SignRevision signs the canonical form of header together with the signer's
// key id, so neither can be swapped without invalidating the signature.
func (s *Signer) SignRevision(header RevisionHeader) (SignedRevision, error) {
	signed := SignedRevision{Header: header, KeyID: s.KeyID()}
	payload, err := signed.payload()
	if err != nil {
		return SignedRevision{}, err
	}
	sig, err := s.Sign(payload)
	if err != nil {
		return SignedRevision{}, err
	}
	signed.Sig = sig
	return signed, nil
}

// VerifyRevision checks a signed revision header against the trusted key.
func VerifyRevision(pub ed25519.PublicKey, signed SignedRevision) error {
	if signed.KeyID != KeyIDFor(pub) {
		return fmt.Errorf("seal: revision signed by %s, expected %s", signed.KeyID, KeyIDFor(pub))
	}
	payload, err := signed.payload()
	if err != nil {
		return err
	}
	return Verify(pub, payload, signed.Sig)
}
