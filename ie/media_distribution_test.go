package ie_test

import (
	"bytes"
	"errors"
	"io"
	"net/netip"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

var _ = registerConstructorFixture(ie.NewMediaDistributionControlInformation, ie.MediaDistributionControlMDFEI|ie.MediaDistributionControlMDFAI)
var _ = registerConstructorFixture(ie.NewMediaDistributionFunctionalityIPAddress, ie.MediaDistributionFunctionalityIPAddressFields{
	Flags: ie.MediaDistributionFunctionalityIPAddressV4, IPv4Address: netip.MustParseAddr("192.0.2.1"),
})

// TS 29.244 V20.2.0 clauses 8.2.25, 8.2.287 and 8.2.289.
func TestMediaDistributionFlags(t *testing.T) {
	features := ie.NewUPFunctionFeatures(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x0c)
	if !features.HasPAPSRR() || !features.HasUPMD() {
		t.Fatal("missing UP features")
	}
	for n := range 256 {
		flags := uint8(n)
		control := ie.New(411, []byte{flags, 0xff})
		if got, err := control.MediaDistributionControlInformation(); err != nil || got != flags&3 || control.HasMDFEI() != (flags&1 != 0) || control.HasMDFAI() != (flags&2 != 0) {
			t.Fatal(flags, got, err)
		}
		wire, err := ie.NewMediaDistributionControlInformation(flags).Marshal()
		if flags > 3 {
			if !errors.Is(err, ie.ErrInvalidValue) {
				t.Fatal(flags, err)
			}
		} else if err != nil || !bytes.Equal(wire, []byte{1, 0x9b, 0, 1, flags}) {
			t.Fatal(wire, err)
		}
		indicator := ie.New(413, []byte{flags, 0xff})
		enabled := flags&1 != 0
		if got, err := indicator.UserPlaneMediaDistributionIndicator(); err != nil || got != enabled || indicator.HasUPMDI() != enabled {
			t.Fatal(flags, got, err)
		}
		if wire, err := ie.NewUserPlaneMediaDistributionIndicator(enabled).Marshal(); err != nil || !bytes.Equal(wire, []byte{1, 0x9d, 0, 1, flags & 1}) {
			t.Fatal(wire, err)
		}
	}
}

// TS 29.244 V20.2.0 figure 8.2.288-1 puts IPv4 before IPv6.
func TestMediaDistributionAddress(t *testing.T) {
	v4 := netip.MustParseAddr("192.0.2.1")
	v6 := netip.MustParseAddr("2001:db8::1")
	for _, tc := range []struct {
		fields ie.MediaDistributionFunctionalityIPAddressFields
		wire   []byte
	}{
		{ie.MediaDistributionFunctionalityIPAddressFields{Flags: ie.MediaDistributionFunctionalityIPAddressV4, IPv4Address: v4}, []byte{2, 192, 0, 2, 1}},
		{ie.MediaDistributionFunctionalityIPAddressFields{Flags: ie.MediaDistributionFunctionalityIPAddressV6, IPv6Address: v6}, []byte{1, 0x20, 1, 0xd, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}},
		{ie.MediaDistributionFunctionalityIPAddressFields{Flags: 3, IPv4Address: v4, IPv6Address: v6}, []byte{3, 192, 0, 2, 1, 0x20, 1, 0xd, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}},
	} {
		f := tc.fields
		if b, err := f.Marshal(); err != nil || !bytes.Equal(b, tc.wire) || f.MarshalLen() != len(b) {
			t.Fatal(b, err)
		}
		buf := bytes.Repeat([]byte{0xa5}, len(tc.wire)+1)
		initial := ie.MediaDistributionFunctionalityIPAddressFields{Flags: 3, IPv4Address: v4, IPv6Address: v6}
		got := initial
		for n := range len(tc.wire) {
			if err := got.UnmarshalBinary(tc.wire[:n]); !errors.Is(err, io.ErrUnexpectedEOF) || got != initial {
				t.Fatal(n, got, err)
			}
			if err := f.MarshalTo(buf[:n]); !errors.Is(err, io.ErrShortBuffer) || !bytes.Equal(buf, bytes.Repeat([]byte{0xa5}, len(buf))) {
				t.Fatal(n, buf, err)
			}
		}
		if err := f.MarshalTo(buf); err != nil || !bytes.Equal(buf[:len(tc.wire)], tc.wire) || buf[len(tc.wire)] != 0xa5 {
			t.Fatal(buf, err)
		}
		buf[0] |= 0xfc
		if err := got.UnmarshalBinary(buf); err != nil || got != f {
			t.Fatal(got, err)
		}
		if decoded, err := ie.New(412, buf).MediaDistributionFunctionalityIPAddress(); err != nil || *decoded != f {
			t.Fatal(decoded, err)
		}
	}
}

func TestMediaDistributionAddressErrors(t *testing.T) {
	v4 := netip.MustParseAddr("192.0.2.1")
	v6 := netip.MustParseAddr("2001:db8::1")
	mapped := netip.MustParseAddr("::ffff:192.0.2.1")
	for _, f := range []ie.MediaDistributionFunctionalityIPAddressFields{
		{}, {Flags: 0x82, IPv4Address: v4}, {Flags: 2}, {Flags: 1},
		{Flags: 1, IPv4Address: v4, IPv6Address: v6}, {Flags: 2, IPv4Address: v4, IPv6Address: v6},
		{Flags: 2, IPv4Address: v6}, {Flags: 1, IPv6Address: v4},
		{Flags: 1, IPv6Address: v6.WithZone("en0")}, {Flags: 1, IPv6Address: mapped},
	} {
		if _, err := f.Marshal(); !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(f, err)
		}
		var enc *ie.EncodeError
		if _, err := ie.NewMediaDistributionFunctionalityIPAddress(f).Marshal(); !errors.As(err, &enc) || enc.Type != 412 || !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(f, err)
		}
	}
	for _, flags := range []byte{0, 0xfc} {
		var dec *ie.DecodeError
		if _, err := ie.New(412, []byte{flags}).MediaDistributionFunctionalityIPAddress(); !errors.As(err, &dec) || dec.Type != 412 || !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(flags, err)
		}
	}
	got, err := ie.ParseMediaDistributionFunctionalityIPAddressFields(append([]byte{1}, mapped.AsSlice()...))
	if err != nil || got.IPv6Address != mapped {
		t.Fatal(got, err)
	}
	var nilFields *ie.MediaDistributionFunctionalityIPAddressFields
	if nilFields.MarshalLen() != 0 || !errors.Is(nilFields.UnmarshalBinary(nil), ie.ErrIENotFound) || !errors.Is(nilFields.MarshalTo(nil), ie.ErrIENotFound) {
		t.Fatal("nil fields")
	}
}
