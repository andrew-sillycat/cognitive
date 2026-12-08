package fact

import (
	"math"
	"strings"
	"testing"
)

func TestCanonicalizeRFC8785(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"object keys sorted", `{"b":1,"a":2}`, `{"a":2,"b":1}`},
		{"nested sorted and array order kept", `{"z":[3,1,2],"a":{"d":4,"c":5}}`, `{"a":{"c":5,"d":4},"z":[3,1,2]}`},
		{"whitespace dropped", "{ \"a\" : 1 ,\n \"b\": [ 1 , 2 ] }", `{"a":1,"b":[1,2]}`},
		{"non-ascii kept literal", `{"k":"€中"}`, `{"k":"€中"}`},
		{"string escapes", "{\"k\":\"a\\\"b\\\\c\\n\\t\\u0001\"}", `{"k":"a\"b\\c\n\t\u0001"}`},
		{"top-level string", `"x"`, `"x"`},
		{"top-level number", ` 42 `, `42`},
		{"top-level null", `null`, `null`},
		{"top-level bool", `true`, `true`},
		{"empty object", `{}`, `{}`},
		{"empty array", `[]`, `[]`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Canonicalize([]byte(tc.in))
			if err != nil {
				t.Fatalf("Canonicalize(%s): %v", tc.in, err)
			}
			if string(got) != tc.want {
				t.Fatalf("Canonicalize(%s) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}

func TestCanonicalizeOrdersKeysByUTF16CodeUnits(t *testing.T) {
	// RFC 8785 §3.2.3 sorts on UTF-16 code units. U+10000 encodes as the
	// surrogate pair D800 DC00, so it must sort before U+E000 even though its
	// code point is larger.
	bmp := "\ue000"
	astral := "\U00010000"
	want := `{"` + astral + `":2,"` + bmp + `":1}`
	got, err := Canonicalize([]byte(`{"` + bmp + `":1,"` + astral + `":2}`))
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestCanonicalizeNumbers(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"zero", `0`, `0`},
		{"negative zero loses sign", `-0`, `0`},
		{"integer", `1`, `1`},
		{"negative integer", `-17`, `-17`},
		{"decimal", `1.5`, `1.5`},
		{"trailing zero trimmed", `1.0`, `1`},
		{"fraction leading zero", `0.1`, `0.1`},
		{"negative fraction", `-2.5`, `-2.5`},
		{"one e20 stays plain", `1e20`, `100000000000000000000`},
		{"one e21 goes exponential", `1e21`, `1e+21`},
		{"one e-6 stays plain", `0.000001`, `0.000001`},
		{"one e-7 goes exponential", `1e-7`, `1e-7`},
		{"pi", `3.141592653589793`, `3.141592653589793`},
		{"max float", `1.7976931348623157e308`, `1.7976931348623157e+308`},
		{"two to 53", `9007199254740992`, `9007199254740992`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Canonicalize([]byte(tc.in))
			if err != nil {
				t.Fatalf("Canonicalize(%s): %v", tc.in, err)
			}
			if string(got) != tc.want {
				t.Fatalf("Canonicalize(%s) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}

func TestCanonicalizeRejects(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{"empty input", []byte(``)},
		{"trailing garbage", []byte(`{} x`)},
		{"two documents", []byte(`{}{}`)},
		{"raw control byte in string", []byte("{\"k\":\"\x01\"}")},
		{"integer beyond ieee754", []byte(`9007199254740993`)},
		{"bad syntax", []byte(`{"a":}`)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := Canonicalize(tc.in); err == nil {
				t.Fatalf("expected error, got %s", got)
			}
		})
	}
}

func TestCanonicalizeJSONRejectsNonFinite(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := CanonicalizeJSON(map[string]any{"n": v}); err == nil {
			t.Fatalf("expected error for %v", v)
		}
	}
}

func TestCanonicalizeIsIdempotent(t *testing.T) {
	docs := []string{
		`{"b":[1,2,{"y":true,"x":null}],"a":"ü"}`,
		`[1e21,1e-7,0.1,-0]`,
		`{"nested":{"deep":{"deeper":[{"k":"v"}]}}}`,
	}
	for _, doc := range docs {
		once, err := Canonicalize([]byte(doc))
		if err != nil {
			t.Fatalf("Canonicalize(%s): %v", doc, err)
		}
		twice, err := Canonicalize(once)
		if err != nil {
			t.Fatalf("Canonicalize twice(%s): %v", once, err)
		}
		if string(once) != string(twice) {
			t.Fatalf("not idempotent: %s vs %s", once, twice)
		}
	}
}

func TestJCSDigestIgnoresFieldOrder(t *testing.T) {
	left := []byte(`{"kind":"entity_type","object_id":"Enterprise","props":{"b":2,"a":1}}`)
	right := []byte(`{"props":{"a":1,"b":2},"object_id":"Enterprise","kind":"entity_type"}`)
	dl, err := JCSDigest(left)
	if err != nil {
		t.Fatalf("JCSDigest(left): %v", err)
	}
	dr, err := JCSDigest(right)
	if err != nil {
		t.Fatalf("JCSDigest(right): %v", err)
	}
	if dl != dr {
		t.Fatalf("digest depends on field order: %s vs %s", dl, dr)
	}
	if !strings.HasPrefix(dl, JCSDigestPrefix) {
		t.Fatalf("digest missing %q prefix: %s", JCSDigestPrefix, dl)
	}
	if hex := strings.TrimPrefix(dl, JCSDigestPrefix); len(hex) != 64 {
		t.Fatalf("digest hex is %d chars, want 64: %s", len(hex), dl)
	}
}

func TestJCSDigestSeparatesDifferentContent(t *testing.T) {
	a, err := JCSDigest([]byte(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := JCSDigest([]byte(`{"a":2}`))
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("different documents produced the same digest")
	}
}
