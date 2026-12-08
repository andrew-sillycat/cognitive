package fact

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// JCSDigestPrefix marks a digest produced by RFC 8785 canonical serialization.
// semantic_blobs.digest and every TBox fingerprint in 02-architecture §3 use
// this format so that two hosts, given the same JSON, compute the same hash
// regardless of key order or number spelling.
const JCSDigestPrefix = "jcs-sha256:"

// Canonicalize rewrites a JSON document into its RFC 8785 (JCS) byte form:
// object keys sorted by UTF-16 code units, no insignificant whitespace,
// ECMAScript number formatting, and ES6 string escaping.
func Canonicalize(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("jcs: decode: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("jcs: trailing content after JSON value")
	}
	var buf bytes.Buffer
	if err := writeCanonical(&buf, value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// CanonicalizeJSON canonicalizes an already-decoded Go value. Raw JSON bytes
// must go through Canonicalize instead; canonicalization is defined on the
// JSON data model, not on Go struct field order.
func CanonicalizeJSON(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("jcs: marshal: %w", err)
	}
	return Canonicalize(raw)
}

// JCSDigest returns the "jcs-sha256:<hex>" fingerprint of a JSON document.
func JCSDigest(raw []byte) (string, error) {
	canonical, err := Canonicalize(raw)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return JCSDigestPrefix + hex.EncodeToString(sum[:]), nil
}

func writeCanonical(buf *bytes.Buffer, value any) error {
	switch v := value.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if v {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case string:
		writeCanonicalString(buf, v)
	case json.Number:
		return writeCanonicalNumber(buf, v.String())
	case []any:
		buf.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			return lessUTF16(utf16.Encode([]rune(keys[i])), utf16.Encode([]rune(keys[j])))
		})
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeCanonicalString(buf, k)
			buf.WriteByte(':')
			if err := writeCanonical(buf, v[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("jcs: unsupported value type %T", value)
	}
	return nil
}

// writeCanonicalString implements ES6 JSON.stringify escaping: only quote,
// reverse solidus and C0 controls are escaped, and non-ASCII passes through.
func writeCanonicalString(buf *bytes.Buffer, s string) {
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\t':
			buf.WriteString(`\t`)
		case '\n':
			buf.WriteString(`\n`)
		case '\f':
			buf.WriteString(`\f`)
		case '\r':
			buf.WriteString(`\r`)
		default:
			if r < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, r)
				continue
			}
			buf.WriteRune(r)
		}
	}
	buf.WriteByte('"')
}

func writeCanonicalNumber(buf *bytes.Buffer, literal string) error {
	f, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		return fmt.Errorf("jcs: invalid number %q: %w", literal, err)
	}
	if !math.IsInf(f, 0) && !math.IsNaN(f) && isIntegerLiteral(literal) && math.Abs(f) >= 1<<53 {
		// Beyond 2^53 an integer no longer survives the float64 round trip,
		// and RFC 8785 numbers are defined as IEEE-754 doubles. Refuse rather
		// than silently digest a different value than the caller wrote.
		if formatNumberOrEmpty(f) != normalizeIntegerLiteral(literal) {
			return fmt.Errorf("jcs: integer %s is not exactly representable as an IEEE-754 double", literal)
		}
	}
	out, err := formatNumber(f)
	if err != nil {
		return err
	}
	buf.WriteString(out)
	return nil
}

func formatNumberOrEmpty(f float64) string {
	out, err := formatNumber(f)
	if err != nil {
		return ""
	}
	return out
}

// formatNumber renders a float64 the way ECMAScript Number::toString does,
// which is what RFC 8785 §3.2.2.3 requires.
func formatNumber(f float64) (string, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", fmt.Errorf("jcs: non-finite number %v", f)
	}
	if f == 0 {
		return "0", nil // RFC 8785: negative zero is serialized as "0".
	}
	if f < 0 {
		out, err := formatNumber(-f)
		if err != nil {
			return "", err
		}
		return "-" + out, nil
	}

	scientific := strconv.FormatFloat(f, 'e', -1, 64) // e.g. "1.2345e+06"
	expAt := strings.IndexByte(scientific, 'e')
	digits := strings.Replace(scientific[:expAt], ".", "", 1)
	exp, err := strconv.Atoi(scientific[expAt+1:])
	if err != nil {
		return "", fmt.Errorf("jcs: format %v: %w", f, err)
	}

	// value = 0.<digits> × 10^k with n significant digits.
	n := len(digits)
	k := exp + 1
	switch {
	case k >= n && k <= 21:
		return digits + strings.Repeat("0", k-n), nil
	case k > 0 && k < n:
		return digits[:k] + "." + digits[k:], nil
	case k <= 0 && k > -6:
		return "0." + strings.Repeat("0", -k) + digits, nil
	default:
		var b strings.Builder
		b.WriteByte(digits[0])
		if n > 1 {
			b.WriteByte('.')
			b.WriteString(digits[1:])
		}
		b.WriteByte('e')
		if k-1 >= 0 {
			b.WriteByte('+')
		}
		b.WriteString(strconv.Itoa(k - 1))
		return b.String(), nil
	}
}

func isIntegerLiteral(literal string) bool {
	return !strings.ContainsAny(literal, ".eE")
}

func normalizeIntegerLiteral(literal string) string {
	negative := strings.HasPrefix(literal, "-")
	digits := strings.TrimPrefix(literal, "-")
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return "0"
	}
	if negative {
		return "-" + digits
	}
	return digits
}

// lessUTF16 compares two UTF-16 code unit sequences, the ordering RFC 8785
// §3.2.3 mandates for object keys.
//
// The spec (01-requirements, 02-architecture) calls this "Unicode 码点序".
// For BMP characters the two orderings are identical; they can only differ for
// supplementary-plane keys (U+10000 encodes as D800 DC00, so it sorts before
// U+E000 by code unit but after it by code point). The RFC ordering is kept on
// purpose — decided 2026-12-08 — so digests stay byte-identical to every other
// RFC 8785 implementation. Do not "fix" this to code point order.
func lessUTF16(a, b []uint16) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return len(a) < len(b)
}
