package ie_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// TS 29.244 V20.2.0 clause 8.2.91 defines exactly two modes.
func TestAdditionalUsageReportsAllWords(t *testing.T) {
	var indication ie.AdditionalUsageReportsValue
	for word := 0; word <= 0xffff; word++ {
		raw := []byte{byte(word >> 8), byte(word)}
		v, err := ie.New(ie.AdditionalUsageReportsInformation, raw).AdditionalUsageReportsInformation()
		if err != nil {
			t.Fatalf("%04x: %v", word, err)
		}
		n, known := v.Count()
		var encoded *ie.IE
		want := uint16(word)
		if word < 0x8000 {
			if !known || n != want || v.HasAURI() || v.String() != fmt.Sprintf("count=%d", word) {
				t.Fatalf("%04x: %v (%d,%t)", word, v, n, known)
			}
			encoded = ie.NewAdditionalUsageReportsCount(n)
		} else {
			if word == 0x8000 {
				indication = v
			}
			if known || n != 0 || !v.HasAURI() || v.String() != "AURI" || v != indication {
				t.Fatalf("%04x: %v (%d,%t)", word, v, n, known)
			}
			encoded = ie.NewAdditionalUsageReportsIndication()
			want = 0x8000
		}
		b, err := encoded.Marshal()
		if err != nil || len(b) != 6 || !bytes.Equal(b[:4], []byte{0, 126, 0, 2}) || binary.BigEndian.Uint16(b[4:]) != want {
			t.Fatalf("%04x: %x %v", word, b, err)
		}
	}
}

func TestAdditionalUsageReportsBoundaries(t *testing.T) {
	for _, n := range []uint16{0x8000, 0x8001, 0xffff} {
		i := ie.NewAdditionalUsageReportsCount(n)
		assertNewIEInvalid(t, i, ie.AdditionalUsageReportsInformation)
		if _, err := i.AdditionalUsageReportsInformation(); !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(n, err)
		}
	}
	for n := range 2 {
		_, err := ie.New(ie.AdditionalUsageReportsInformation, make([]byte, n)).AdditionalUsageReportsInformation()
		var de *ie.DecodeError
		if !errors.As(err, &de) || de.Type != ie.AdditionalUsageReportsInformation || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(n, err)
		}
	}
	for _, raw := range [][]byte{{0, 126, 0, 2, 0x80, 3}, {0, 126, 0, 3, 0x80, 3, 42}} {
		i, err := ie.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		v, err := i.AdditionalUsageReportsInformation()
		if n, ok := v.Count(); err != nil || ok || n != 0 || !v.HasAURI() {
			t.Fatal(v, err)
		}
		if b, err := i.Marshal(); err != nil || !bytes.Equal(b, raw) {
			t.Fatal(b, err)
		}
		if !bytes.Equal(ie.NewAdditionalUsageReportsIndication().Payload, []byte{0x80, 0}) {
			t.Fatal("noncanonical indication")
		}
	}
}
