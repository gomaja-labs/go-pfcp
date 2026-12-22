package ie_test

import (
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func BenchmarkIEEqual(b *testing.B) {
	leaf := ie.NewNetworkInstance("example")
	group := ie.NewCreatePDR(ie.NewPDRID(1), ie.NewPDI(leaf))
	for _, tc := range []struct {
		name string
		item *ie.IE
	}{{"Leaf", leaf}, {"Grouped", group}} {
		b.Run(tc.name, func(b *testing.B) {
			wire, err := tc.item.Marshal()
			if err != nil {
				b.Fatal(err)
			}
			other, err := ie.Parse(wire)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				if !tc.item.Equal(other) {
					b.Fatal("unequal")
				}
			}
		})
	}
}

func BenchmarkIEDecode(b *testing.B) {
	wire, err := ie.NewCreatePDR(ie.NewPDRID(1), ie.NewPDI(ie.NewNetworkInstance("example"))).Marshal()
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Borrowed", func(b *testing.B) {
		for b.Loop() {
			if _, err := ie.Parse(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("CopyInput", func(b *testing.B) {
		opts := ie.DecodeOptions{CopyInput: true}
		for b.Loop() {
			if _, err := opts.Parse(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("UnmarshalBinary", func(b *testing.B) {
		var dst ie.IE
		for b.Loop() {
			if err := dst.UnmarshalBinary(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
}
