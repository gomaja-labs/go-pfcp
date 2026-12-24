package ie_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// TS 29.244 §§8.1.2, 8.2.56, 8.2.94 and 8.2.95. Only the selected
// values contribute to typed output. Raw IE forwarding preserves the input.
func TestOuterHeaderCreationSelectedTagFields(t *testing.T) {
	for _, tc := range []struct {
		desc byte
		want []byte
	}{
		{0x40, []byte{1, 7, 0}},
		{0x80, []byte{4, 0xf0, 0xff}},
		{0xc0, []byte{1, 7, 0, 4, 0xf0, 0xff}},
	} {
		raw := []byte{tc.desc, 0}
		if tc.desc&0x40 != 0 {
			raw = append(raw, 0xf9, 0xff, 0xff)
		}
		if tc.desc&0x80 != 0 {
			raw = append(raw, 0xfc, 0xff, 0xff)
		}
		before := bytes.Clone(raw)
		fields, err := ie.ParseOuterHeaderCreationFields(raw)
		if err != nil {
			t.Fatal(err)
		}
		got, err := fields.Marshal()
		if err != nil || !bytes.Equal(got, append([]byte{tc.desc, 0}, tc.want...)) || !bytes.Equal(raw, before) {
			t.Errorf("description %x: got %x, input %x, err %v", tc.desc, got, raw, err)
		}
	}
}

// TS 29.244 §§7.6.7 and 8.1.1. Check that the sibling allocation boundary
// changes neither the decode budget nor the location of a framing error.
func TestGroupedSiblingBoundaries(t *testing.T) {
	for _, tc := range catalogueGrouped() {
		t.Run(tc.typ.String(), func(t *testing.T) {
			children := make([]*ie.IE, 65)
			for k := range children {
				children[k] = ie.NewVendorSpecificIE(0x8001, 42, []byte{byte(k)})
			}
			wire, err := tc.newIE(children...).Marshal()
			if err != nil {
				t.Fatal(err)
			}
			opts := ie.DecodeOptions{MaxIEs: len(children) + 1, CopyInput: true}
			got, err := opts.Parse(wire)
			if err != nil || len(got.ChildIEs) != len(children) {
				t.Fatal("child count", err)
			}
			opts.MaxIEs--
			if _, err := opts.Parse(wire); !errors.Is(err, ie.ErrLimitExceeded) {
				t.Fatal("count limit", err)
			}
			// The final child now advertises two payload octets instead of one.
			wire[len(wire)-4] = 4
			var de *ie.DecodeError
			if _, err := ie.Parse(wire); !errors.As(err, &de) || !errors.Is(err, ie.ErrInvalidLength) || de.Offset != len(wire)-7 || de.Occurrence != 64 || len(de.Path) != 1 || de.Path[0] != tc.typ {
				t.Fatal("framing location", err)
			}
			clear(wire)
			for k, child := range got.ChildIEs {
				if !child.Equal(children[k]) || cap(child.Payload) != 1 {
					t.Fatalf("child %d changed", k)
				}
			}
		})
	}
}
