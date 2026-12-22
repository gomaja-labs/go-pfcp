package wire

import (
	"bytes"
	"strings"
	"testing"
)

func TestFQDNBounds(t *testing.T) {
	for _, name := range []string{strings.Repeat("x", 64), "a..b", strings.Repeat("x.", 128)} {
		if got := EncodeFQDN(name); got != nil {
			t.Errorf("accepted invalid name of length %d", len(name))
		}
	}
	for _, name := range []string{"a.b", strings.Repeat("x", 63) + ".b", strings.Repeat("x", 63) + "." + strings.Repeat("y", 63) + "." + strings.Repeat("z", 63) + "." + strings.Repeat("w", 61)} {
		wire := EncodeFQDN(name)
		if wire == nil || DecodeFQDN(wire) != name {
			t.Errorf("valid name of length %d lost", len(name))
		}
	}
	for _, wire := range [][]byte{{3, 'a'}, {1, 'a', 3, 'b'}, append([]byte{64}, bytes.Repeat([]byte{'a'}, 64)...), {0xc0, 0}} {
		if got := DecodeFQDN(wire); got != "" {
			t.Error("accepted malformed name")
		}
	}
}

func TestFQDNLabelBoundaries(t *testing.T) {
	for _, name := range []string{"", ".", "a."} {
		if EncodeStrictFQDN(name) != nil || EncodeFQDN(name) == nil {
			t.Fatalf("root handling for %q", name)
		}
	}
	for _, b := range [][]byte{{3, 'a', '.', 'b'}, {1, 'a', 0, 1, 'b'}, {0xc0, 1}, {64}, {2, 'a'}, bytes.Repeat([]byte{1, 'x'}, 128)} {
		if DecodeFQDN(b) != "" || DecodeStrictFQDN(b) != "" {
			t.Fatalf("accepted %x", b)
		}
	}
	b := []byte{1, 'a', 0}
	if DecodeFQDN(b) != "a" || DecodeStrictFQDN(b) != "" {
		t.Fatal("explicit root")
	}
	if DecodeStrictFQDN([]byte{2, 'a', 0}) != "a\x00" {
		t.Fatal("zero within a label")
	}
}

func FuzzFQDN(f *testing.F) {
	for _, b := range [][]byte{{1, 'a', 1, 'b'}, {3, 'a', '.', 'b'}, {1, 'a', 0}, {0}, {2, 'a', 0}, []byte("a.b")} {
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if name := DecodeStrictFQDN(b); name != "" && !bytes.Equal(EncodeStrictFQDN(name), b) {
			t.Fatalf("ambiguous %x", b)
		}
		if name := DecodeFQDN(b); name != "" {
			canonical := EncodeFQDN(name)
			if !bytes.Equal(canonical, b) && !bytes.Equal(append(canonical, 0), b) {
				t.Fatalf("ambiguous %x", b)
			}
		}
		if encoded := EncodeStrictFQDN(string(b)); encoded != nil && DecodeStrictFQDN(encoded) != string(b) {
			t.Fatalf("lost name %q", b)
		}
		if encoded := EncodeFQDN(string(b)); encoded != nil && DecodeFQDN(encoded) != strings.TrimSuffix(string(b), ".") {
			t.Fatalf("lost name %q", b)
		}
	})
}
