package seal

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeKeyFile(t *testing.T, dir string, mode os.FileMode, private ed25519.PrivateKey) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	path := filepath.Join(dir, "issuer.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), mode); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod key: %v", err)
	}
	return path
}

func TestLoadSignerAcceptsPrivateKeyFile(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	path := writeKeyFile(t, t.TempDir(), 0o600, priv)

	signer, err := LoadSigner(path)
	if err != nil {
		t.Fatalf("LoadSigner: %v", err)
	}
	if signer.KeyID() == "" {
		t.Fatal("empty key id")
	}
	if !signer.PublicKey().Equal(pub) {
		t.Fatal("public key mismatch")
	}
}

func TestLoadSignerAcceptsReadOnlyKeyFile(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	path := writeKeyFile(t, t.TempDir(), 0o400, priv)
	if _, err := LoadSigner(path); err != nil {
		t.Fatalf("LoadSigner(0400): %v", err)
	}
}

func TestLoadSignerRejectsLoosePermissions(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []os.FileMode{0o644, 0o640, 0o666, 0o604, 0o660} {
		t.Run(mode.String(), func(t *testing.T) {
			path := writeKeyFile(t, t.TempDir(), mode, priv)
			_, err := LoadSigner(path)
			if err == nil {
				t.Fatalf("LoadSigner accepted mode %v", mode)
			}
			if !strings.Contains(err.Error(), "permission") {
				t.Fatalf("error does not mention permission: %v", err)
			}
		})
	}
}

func TestLoadSignerRejectsSymlink(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	target := writeKeyFile(t, dir, 0o600, priv)
	link := filepath.Join(dir, "issuer-link.pem")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if _, err := LoadSigner(link); err == nil {
		t.Fatal("LoadSigner followed a symlink")
	} else if !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("error does not mention symlink: %v", err)
	}
}

func TestLoadSignerRejectsMissingFile(t *testing.T) {
	if _, err := LoadSigner(filepath.Join(t.TempDir(), "absent.pem")); err == nil {
		t.Fatal("expected error for missing key file")
	}
}

func TestLoadSignerAcceptsRawSeed(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "seed.key")
	if err := os.WriteFile(path, priv.Seed(), 0o600); err != nil {
		t.Fatal(err)
	}
	signer, err := LoadSigner(path)
	if err != nil {
		t.Fatalf("LoadSigner(seed): %v", err)
	}
	if !signer.PublicKey().Equal(pub) {
		t.Fatal("public key mismatch")
	}
}

func TestLoadSignerRejectsMalformedKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "junk.key")
	if err := os.WriteFile(path, []byte("not a key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSigner(path); err == nil {
		t.Fatal("expected error for malformed key")
	}
}

func TestSignVerifyRoundTrip(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := NewSigner(priv)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(`{"release_id":"corporate-credit-dd-v1@1.0.0"}`)
	sig, err := signer.Sign(payload)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify(pub, payload, sig); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if err := signer.Verify(payload, sig); err != nil {
		t.Fatalf("Signer.Verify: %v", err)
	}

	if err := Verify(pub, []byte(`{"release_id":"evil@9.9.9"}`), sig); err == nil {
		t.Fatal("verified a tampered payload")
	}
	tampered := sig[:len(sig)-4] + "AAAA"
	if err := Verify(pub, payload, tampered); err == nil {
		t.Fatal("verified a tampered signature")
	}
	otherPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(otherPub, payload, sig); err == nil {
		t.Fatal("verified with the wrong key")
	}
}

func TestKeyIDIsStableAndDerivedFromPublicKey(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	first, err := NewSigner(priv)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewSigner(priv)
	if err != nil {
		t.Fatal(err)
	}
	if first.KeyID() != second.KeyID() {
		t.Fatalf("key id not stable: %s vs %s", first.KeyID(), second.KeyID())
	}
	if !strings.HasPrefix(first.KeyID(), "ed25519:") {
		t.Fatalf("key id lacks algorithm prefix: %s", first.KeyID())
	}
	_, otherPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o, err := NewSigner(otherPriv)
	if err != nil {
		t.Fatal(err)
	}
	if o.KeyID() == first.KeyID() {
		t.Fatal("different keys share a key id")
	}
}

func TestRevisionHeaderRejectsRollback(t *testing.T) {
	header := RevisionHeader{
		Scope:     "tenant-a",
		RefName:   "channel/bank-dd-prod",
		TargetID:  "corporate-credit-dd-v1@1.0.1",
		Revision:  6,
		UpdatedBy: "human:credit-officer-1",
		IssuedAt:  time.Unix(1700000000, 0).UTC(),
	}
	if err := header.Validate(5); err != nil {
		t.Fatalf("Validate(current=5): %v", err)
	}
	if err := header.Validate(6); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("replayed revision accepted: %v", err)
	}
	if err := header.Validate(7); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("future revision accepted: %v", err)
	}
}

func TestSignedRevisionRoundTrip(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := NewSigner(priv)
	if err != nil {
		t.Fatal(err)
	}
	header := RevisionHeader{
		Scope:     "tenant-a",
		RefName:   "channel/bank-dd-prod",
		TargetID:  "corporate-credit-dd-v1@1.0.1",
		Revision:  6,
		UpdatedBy: "human:credit-officer-1",
		IssuedAt:  time.Unix(1700000000, 0).UTC(),
	}
	signed, err := signer.SignRevision(header)
	if err != nil {
		t.Fatalf("SignRevision: %v", err)
	}
	if err := VerifyRevision(pub, signed); err != nil {
		t.Fatalf("VerifyRevision: %v", err)
	}
	if signed.KeyID != signer.KeyID() {
		t.Fatalf("signed key id = %s, want %s", signed.KeyID, signer.KeyID())
	}

	signed.Header.TargetID = "corporate-credit-dd-v1@0.0.1"
	if err := VerifyRevision(pub, signed); err == nil {
		t.Fatal("verified a tampered revision header")
	}
}

func TestNewSignerRejectsWrongKeySize(t *testing.T) {
	if _, err := NewSigner(ed25519.PrivateKey([]byte("short"))); err == nil {
		t.Fatal("accepted a malformed private key")
	}
}
