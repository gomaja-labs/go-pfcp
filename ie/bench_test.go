package ie_test

import (
	"net"
	"strconv"
	"testing"
	"time"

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

func BenchmarkCreatePDRFieldsIE(b *testing.B) {
	f := ie.CreatePDRFields{PDRID: ie.NewPDRID(1), PDI: ie.NewPDI(ie.NewSourceInterface(0))}
	for b.Loop() {
		_ = f.IE()
	}
}

func BenchmarkRemoteGTPUPeerMarshalTo(b *testing.B) {
	f := ie.RemoteGTPUPeerFields{Flags: 0x12, IPv4Address: net.IPv4(192, 0, 2, 1), RecoveryTimestamp: time.Unix(1700000000, 0)}
	dst := make([]byte, f.MarshalLen())
	for b.Loop() {
		if err := f.MarshalTo(dst); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGroupedConstruction(b *testing.B) {
	for _, n := range []int{100, 500, 1000} {
		children := make([]*ie.IE, n)
		for j := range children {
			children[j] = ie.NewURRID(uint32(j))
		}
		b.Run("Add/"+strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				g := ie.NewCreatePDR()
				for _, c := range children {
					if err := g.Add(c); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
		b.Run("Builder/"+strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				var builder ie.Builder
				builder.Grow(n)
				for _, c := range children {
					builder.Add(c)
				}
				_ = builder.Grouped(ie.CreatePDR)
			}
		})
		b.Run("Bulk/"+strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				_ = ie.NewCreatePDR(children...)
			}
		})
	}
}

func BenchmarkRuleAndValue(b *testing.B) {
	v4 := net.IPv4(192, 0, 2, 1)
	for _, tc := range []struct {
		name  string
		build func() *ie.IE
	}{
		{"PDR", func() *ie.IE {
			return ie.NewCreatePDR(ie.NewPDRID(1), ie.NewPrecedence(1), ie.NewPDI(ie.NewSourceInterface(0), ie.NewNetworkInstanceFQDN("internet.example")), ie.NewFARID(1))
		}},
		{"FAR", func() *ie.IE {
			return ie.NewCreateFAR(ie.NewFARID(1), ie.NewApplyAction(2), ie.NewForwardingParameters(ie.NewDestinationInterface(1)))
		}},
		{"QER", func() *ie.IE { return ie.NewCreateQER(ie.NewQERID(1), ie.NewGateStatus(0, 0), ie.NewQFI(9)) }},
		{"URR", func() *ie.IE {
			return ie.NewCreateURR(ie.NewURRID(1), ie.NewMeasurementMethod(false, true, false), ie.NewReportingTriggers(1, 0))
		}},
		{"FTEID", func() *ie.IE { return ie.NewFTEID(1, 42, v4, nil, 0) }},
		{"FSEID", func() *ie.IE { return ie.NewFSEID(42, v4, nil) }},
		{"QFI", func() *ie.IE { return ie.NewQFI(9) }},
		{"VolumeMeasurement", func() *ie.IE { return ie.NewVolumeMeasurement(0x3f, 300, 100, 200, 30, 10, 20) }},
		{"NetworkInstance", func() *ie.IE { return ie.NewNetworkInstanceFQDN("internet.example") }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			item := tc.build()
			buf, err := item.Marshal()
			if err != nil {
				b.Fatal(err)
			}
			b.Run("New", func(b *testing.B) {
				for b.Loop() {
					tc.build()
				}
			})
			b.Run("Parse", func(b *testing.B) {
				for b.Loop() {
					if _, err := ie.Parse(buf); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Marshal", func(b *testing.B) {
				for b.Loop() {
					if _, err := item.Marshal(); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("MarshalTo", func(b *testing.B) {
				dst := make([]byte, len(buf))
				for b.Loop() {
					if err := item.MarshalTo(dst); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
