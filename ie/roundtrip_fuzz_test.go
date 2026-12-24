package ie_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// Check both encoder entry points and the ownership contract on a fresh decode.
func checkOwnedRoundTrip(t *testing.T, src, dst handwrittenFields) []byte {
	t.Helper()
	wire, err := src.Marshal()
	if err != nil || len(wire) != src.MarshalLen() {
		t.Fatalf("%T size %d, want %d: %v", src, len(wire), src.MarshalLen(), err)
	}
	buf := bytes.Repeat([]byte{0xa5}, len(wire)+1)
	if err := src.MarshalTo(buf); err != nil || !bytes.Equal(buf[:len(wire)], wire) || buf[len(wire)] != 0xa5 {
		t.Fatalf("%T MarshalTo: %v", src, err)
	}
	if err := src.MarshalTo(buf[:len(wire)-1]); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("%T short buffer: %v", src, err)
	}
	if err := dst.UnmarshalBinary(buf[:len(wire)]); err != nil {
		t.Fatalf("%T decode: %v", dst, err)
	}
	clear(buf)
	got, err := dst.Marshal()
	if err != nil || !bytes.Equal(got, wire) || dst.MarshalLen() != len(wire) {
		t.Fatalf("%T owned round trip: %v", dst, err)
	}
	return wire
}

// TS 29.244 §§8.2.3, 8.2.37, 8.2.56 and 8.2.62. Generate valid combinations
// so choices without explicit addresses are exercised as often as dual stack.
func FuzzTunnelFieldRoundTrip(f *testing.F) {
	for mask := range 96 {
		f.Add(byte(mask), uint64(42), byte(64))
	}
	f.Fuzz(func(t *testing.T, mode byte, id uint64, prefix byte) {
		var v4, v6 net.IP
		fam := mode%3 + 1
		if fam&1 != 0 {
			v4 = net.IP{192, 0, 2, byte(id)}
		}
		if fam&2 != 0 {
			v6 = net.IP{0x20, 1, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, byte(id)}
		}
		seid := checkOwnedRoundTrip(t, ie.NewFSEIDFields(id, v4, v6), &ie.FSEIDFields{})
		if !bytes.Equal(seid[9:], append(bytes.Clone(v4), v6...)) {
			t.Fatal("F-SEID address order")
		}
		ft := ie.NewFTEIDFields(fam, uint32(id), v4, v6, 0)
		if mode&4 != 0 {
			ft = ie.NewFTEIDFields(fam|4, 0, nil, nil, 0)
			if mode&8 != 0 {
				ft.SetChIDFlag()
				ft.ChooseID = byte(id)
			}
		}
		checkOwnedRoundTrip(t, ft, &ie.FTEIDFields{})
		outer := &ie.OuterHeaderCreationFields{OuterHeaderCreationDescription: uint16(fam) << 8, TEID: uint32(id), IPv4Address: v4, IPv6Address: v6}
		if mode&16 != 0 {
			outer.OuterHeaderCreationDescription <<= 2
			outer.TEID = 0
			outer.PortNumber = uint16(id)
		}
		checkOwnedRoundTrip(t, outer, &ie.OuterHeaderCreationFields{})
		ue := &ie.UEIPAddressFields{Flags: seid[0] | (mode & 4), IPv4Address: v4, IPv6Address: v6}
		if v4 != nil && mode&8 != 0 {
			ue.Flags = ue.Flags&^2 | 0x10
			ue.IPv4Address = nil
		}
		if v6 != nil {
			if mode&16 != 0 {
				ue.Flags = ue.Flags&^1 | 0x20
				ue.IPv6Address = nil
			}
			switch (mode >> 5) % 3 {
			case 1:
				ue.Flags |= 8
				ue.IPv6PrefixDelegationBits = prefix % 65
			case 2:
				ue.Flags |= 0x40
				ue.IPv6PrefixLength = prefix % 129
			}
		}
		checkOwnedRoundTrip(t, ue, &ie.UEIPAddressFields{})
	})
}

// TS 29.244 §§8.2.4, 8.2.38, 8.2.101 and 8.2.117.
func FuzzNameAndUserIDRoundTrip(f *testing.F) {
	f.Add(uint32(0), byte(0))
	f.Add(uint32(999999999), byte(62))
	f.Fuzz(func(t *testing.T, suffix uint32, size byte) {
		label := strings.Repeat("x", int(size%63)+1)
		name := label + ".example"
		instance := ie.NewNetworkInstanceFQDN(name)
		wire := checkOwnedRoundTrip(t, instance, &ie.IE{})
		parsed, err := ie.Parse(wire)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.NetworkInstanceFQDN(); err != nil || got != name {
			t.Fatal("network instance", err)
		}
		if got, err := ie.NewNodeIDFQDN(name).NodeID(); err != nil || got.FQDN != name {
			t.Fatal("node ID", err)
		}
		apn := label[:min(62, len(label))] + ".mnc001.mcc001.gprs"
		if got, err := ie.NewAPNDNN(apn).APNDNN(); err != nil || got != apn {
			t.Fatal("APN/DNN", err)
		}
		digits := fmt.Sprintf("%09d", suffix%1000000000)
		user := ie.NewUserIDFields(15, "001001"+digits, "123456789012345", "1"+digits, label+"@example.org")
		checkOwnedRoundTrip(t, user, &ie.UserIDFields{})
	})
}

// Test framing independently of procedural applicability (TS 29.244 §8.1.1).
func FuzzGroupedRoundTrip(f *testing.F) {
	for _, n := range []byte{0, 1, 30, 31, 32, 63, 64} {
		f.Add(n, byte(15), uint32(42))
	}
	f.Fuzz(func(t *testing.T, width, depth byte, id uint32) {
		vendor := ie.NewVendorSpecificIE(0x8001, 42, []byte{byte(id)})
		group := vendor
		for range int(depth%16) + 1 {
			group = ie.NewCreatePDR(ie.NewPDRID(uint16(id)), group)
		}
		wire := checkOwnedRoundTrip(t, group, &ie.IE{})
		parsed, err := ie.Parse(wire)
		if err != nil || !parsed.Equal(group) {
			t.Fatal("group replay", err)
		}
		list := bytes.Repeat(wire, int(width%66)+1)
		ies, err := ie.ParseMultiIEs(list)
		if err != nil || len(ies) != int(width%66)+1 {
			t.Fatal("list size", err)
		}
		for _, item := range ies {
			if !item.Equal(group) || item.MarshalLen() != len(wire) {
				t.Fatal("list element changed")
			}
		}
	})
}
