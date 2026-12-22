package ie_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// TS 29.244 V20.2.0 Table 8.2.1-1, including notes 1 and 2.
func TestCauseValues(t *testing.T) {
	for n := range 256 {
		code := uint8(n)
		normalized, err := ie.NormalizeCause(code)
		name := ie.CauseName(code)
		if code == 0 {
			if normalized != 0 || !errors.Is(err, ie.ErrInvalidValue) || name != "Reserved (0)" {
				t.Fatal(normalized, err, name)
			}
			var enc *ie.EncodeError
			if _, err := ie.NewCause(0).Marshal(); !errors.As(err, &enc) || enc.Type != ie.Cause || !errors.Is(err, ie.ErrInvalidValue) {
				t.Fatal(err)
			}
			var dec *ie.DecodeError
			if got, err := ie.New(ie.Cause, []byte{0}).Cause(); got != 0 || !errors.As(err, &dec) || dec.Type != ie.Cause || !errors.Is(err, ie.ErrInvalidValue) {
				t.Fatal(got, err)
			}
			continue
		}
		want := code
		switch {
		case n >= 4 && n <= 63:
			want = 1
			if name != fmt.Sprintf("Spare acceptance (%d)", n) {
				t.Fatal(n, name)
			}
		case n >= 94:
			want = 64
			if name != fmt.Sprintf("Spare rejection (%d)", n) {
				t.Fatal(n, name)
			}
		default:
			if name == "" || strings.HasPrefix(name, "Spare") || strings.HasPrefix(name, "Reserved") {
				t.Fatal(n, name)
			}
		}
		if normalized != want || err != nil {
			t.Fatalf("cause %d normalized to %d, want %d: %v", code, normalized, want, err)
		}
		if got, err := ie.NewCause(code).Cause(); err != nil || got != code {
			t.Fatal(n, got, err)
		}
	}
	for code, want := range map[uint8]string{1: "Request accepted (success)", 3: "Request partially accepted", 64: "Request rejected (reason not specified)", 92: "PFD Application Id Unknown", 93: "Unknown Rule"} {
		if got := ie.CauseName(code); got != want {
			t.Errorf("%d: got %q, want %q", code, got, want)
		}
	}
}
