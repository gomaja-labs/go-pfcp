package ie_test

import (
	"bytes"
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func TestSelectedCounters(t *testing.T) {
	for _, tc := range []struct {
		newIE func(byte) *ie.IE
		f     handwrittenFields
		width int
		spare byte
	}{
		{func(v byte) *ie.IE { return ie.NewVolumeThreshold(v, 1, 0, 0) }, &ie.VolumeThresholdFields{}, 8, 8},
		{func(v byte) *ie.IE { return ie.NewSubsequentVolumeThreshold(v, 1, 0, 0) }, &ie.SubsequentVolumeThresholdFields{}, 8, 8},
		{func(v byte) *ie.IE { return ie.NewVolumeQuota(v, 1, 0, 0) }, &ie.VolumeQuotaFields{}, 8, 8},
		{func(v byte) *ie.IE { return ie.NewSubsequentVolumeQuota(v, 1, 0, 0) }, &ie.SubsequentVolumeQuotaFields{}, 8, 8},
		{func(v byte) *ie.IE { return ie.NewVolumeMeasurement(v, 1, 0, 0, 0, 0, 0) }, &ie.VolumeMeasurementFields{}, 8, 64},
		{func(v byte) *ie.IE { return ie.NewPacketDelayThresholds(v, 1, 0, 0) }, &ie.PacketDelayThresholdsFields{}, 4, 8},
	} {
		t.Run(tc.newIE(1).Type.String(), func(t *testing.T) {
			if _, err := tc.f.Marshal(); !errors.Is(err, ie.ErrInvalidValue) {
				t.Fatal(err)
			}
			for _, v := range []byte{0, 2, 1 | tc.spare} {
				assertInvalidConstructor(t, tc.newIE(v))
			}
			for _, v := range []byte{0, tc.spare} {
				if e := tc.f.UnmarshalBinary([]byte{v, 0}); !errors.Is(e, ie.ErrInvalidValue) {
					t.Fatal(v, e)
				}
			}
			b := make([]byte, 1+tc.width)
			b[0] = 1 | tc.spare
			b[tc.width] = 1
			if err := tc.f.UnmarshalBinary(b); err != nil {
				t.Fatal(err)
			}
			b[0] = 1
			got, err := tc.f.Marshal()
			if err != nil || !bytes.Equal(got, b) || !bytes.Equal(tc.newIE(1).Payload, b) {
				t.Fatal(got, err)
			}
		})
	}
	assertInvalidConstructor(t, ie.NewNumberOfUEIPAddresses(4, 0, 0))
	f, err := ie.ParseNumberOfUEIPAddressesFields([]byte{0xfc})
	if err != nil || f.Flags != 0 {
		t.Fatal(f, err)
	}
	if b, e := f.Marshal(); e != nil || !bytes.Equal(b, []byte{0}) {
		t.Fatal(b, e)
	}
}

func TestConditionalAddressSelections(t *testing.T) {
	for _, tc := range []struct {
		f    handwrittenFields
		wire []byte
	}{
		{&ie.FTEIDFields{Flags: 4}, []byte{4}}, {&ie.FTEIDFields{Flags: 9, IPv4Address: net.IP{192, 0, 2, 1}}, []byte{9, 0, 0, 0, 1, 192, 0, 2, 1}},
		{&ie.FSEIDFields{}, []byte{252, 0, 0, 0, 0, 0, 0, 0, 1}},
		{&ie.UEIPAddressFields{Flags: 0x12}, []byte{0x12}}, {&ie.UEIPAddressFields{Flags: 0x21}, []byte{0x21}},
		{&ie.AlternativeSMFIPAddressFields{}, []byte{252, 0}}, {&ie.CPPFCPEntityIPAddressFields{}, []byte{252, 0}},
		{&ie.RemoteGTPUPeerFields{}, []byte{224}},
		{&ie.IPAddressAndPortNumberReplacementFields{Flags: 4}, []byte{4, 0, 1}},
		{&ie.IPAddressAndPortNumberReplacementFields{Flags: 65}, []byte{65, 192, 0, 2, 1}},
		{&ie.L2TPUserAuthenticationFields{Type: 1}, []byte{0, 1, 0}},
		{&ie.L2TPUserAuthenticationFields{Type: 2}, []byte{0, 2, 0}},
		{&ie.L2TPUserAuthenticationFields{Type: 3}, []byte{0, 3, 0}},
		{&ie.L2TPUserAuthenticationFields{Type: 5}, []byte{0, 5, 0}},
	} {
		if e := tc.f.UnmarshalBinary(tc.wire); !errors.Is(e, ie.ErrInvalidValue) {
			t.Errorf("%T accepted %x: %v", tc.f, tc.wire, e)
		}
		if _, e := tc.f.Marshal(); !errors.Is(e, ie.ErrInvalidValue) {
			t.Errorf("%T: %v", tc.f, e)
		}
	}
	for flags := range 16 {
		if flags == 1 || flags == 2 || flags == 5 || flags == 6 || flags == 8 {
			continue
		}
		b := make([]byte, 33)
		b[0] = byte(flags)
		if _, e := ie.ParseIPMulticastAddressFields(b); !errors.Is(e, ie.ErrInvalidValue) {
			t.Errorf("multicast flags %d: %v", flags, e)
		}
	}
	a, b := net.ParseIP("192.0.2.1"), net.ParseIP("192.0.2.2")
	if _, e := ie.NewIPMulticastAddress(a, nil, b, nil).IPMulticastAddress(); e != nil {
		t.Fatal(e)
	}
	assertInvalidConstructor(t, ie.NewIPMulticastAddress(a, nil, nil, net.ParseIP("2001:db8::1")))
	assertInvalidConstructor(t, ie.NewIPMulticastAddress(a, nil, net.ParseIP("2001:db8::1"), nil))
	assertInvalidConstructor(t, ie.NewPMFControlInformation(4, 64))
	q, e := ie.ParsePMFControlInformationFields([]byte{0xfc, 2, 0xc0, 0xff})
	if e != nil || !bytes.Equal(q.QFIs, []byte{0, 63}) {
		t.Fatal(q, e)
	}
}

func TestIPPrefixLimits(t *testing.T) {
	for _, tc := range []struct{ flags, max byte }{{0x28, 64}, {0x60, 128}} {
		for _, v := range []byte{0, tc.max, tc.max + 1} {
			var d, p byte
			if tc.flags == 0x28 {
				d = v
			} else {
				p = v
			}
			_, send := ie.NewUEIPAddress(tc.flags, "", "", d, p).Marshal()
			_, recv := ie.ParseUEIPAddressFields([]byte{tc.flags, v})
			if (send != nil) != (v > tc.max) || (recv != nil) != (v > tc.max) {
				t.Error(tc, v, send, recv)
			}
		}
	}
	for _, tc := range []struct {
		flags, max byte
		v4, v6     net.IP
	}{{6, 32, net.IP{192, 0, 2, 1}, nil}, {5, 128, nil, net.ParseIP("2001:db8::1")}} {
		for _, v := range []byte{0, tc.max, tc.max + 1} {
			f := ie.SourceIPAddressFields{Flags: tc.flags, IPv4Address: tc.v4, IPv6Address: tc.v6, MaskPrefixLength: v}
			raw := append([]byte{tc.flags}, tc.v4...)
			raw = append(raw, tc.v6...)
			raw = append(raw, v)
			_, send := f.Marshal()
			_, recv := ie.ParseSourceIPAddressFields(raw)
			if (send != nil) != (v > tc.max) || (recv != nil) != (v > tc.max) {
				t.Error(tc, v, send, recv)
			}
		}
	}
}

func TestPFDDomainPairs(t *testing.T) {
	pairs := []ie.DomainNameAndProtocol{{DomainName: "a", DomainNameProtocol: "bc"}, {DomainName: "de", DomainNameProtocol: "f"}}
	wire := []byte{128, 0, 0, 14, 0, 1, 'a', 0, 2, 'b', 'c', 0, 2, 'd', 'e', 0, 1, 'f'}
	item := ie.NewPFDContents("", "", "", nil, "", nil, nil, pairs)
	if !bytes.Equal(item.Payload, wire) {
		t.Fatalf("%x", item.Payload)
	}
	f, e := ie.ParsePFDContentsFields(wire)
	if e != nil || !reflect.DeepEqual(f.AdditionalDomainNameAndProtocol, pairs) {
		t.Fatal(f, e)
	}
	assertInvalidConstructor(t, ie.NewPFDContents("", "", "", nil, "udp", nil, nil, nil))
	for _, pair := range []ie.DomainNameAndProtocol{{DomainName: "abc"}, {DomainNameProtocol: "udp"}} {
		assertInvalidConstructor(t, ie.NewPFDContents("", "", "", nil, "", nil, nil, []ie.DomainNameAndProtocol{pair}))
	}
	for _, b := range [][]byte{{16, 0, 0, 1, 'a'}, {128, 0, 0, 0}, {128, 0, 0, 3, 0, 1, 'a'}, {128, 0, 0, 5, 0, 1, 'a', 0, 0}, {128, 0, 0, 4, 0, 1, 'a', 0, 0, 1, 'b'}} {
		if e := f.UnmarshalBinary(b); e == nil || !reflect.DeepEqual(f.AdditionalDomainNameAndProtocol, pairs) {
			t.Fatal(b, e)
		}
	}
}

func TestEmbeddedVLANTags(t *testing.T) {
	mac := net.HardwareAddr{0, 1, 2, 3, 4, 5}
	for _, newList := range []func(*ie.IE, *ie.IE, ...net.HardwareAddr) *ie.IE{ie.NewMACAddressesDetected, ie.NewMACAddressesRemoved} {
		assertInvalidConstructor(t, newList(nil, nil))
		assertInvalidConstructor(t, newList(ie.NewSTAG(7, 1, 0, 1), nil, mac))
		assertInvalidConstructor(t, newList(nil, ie.NewCTAG(7, 1, 0, 1), mac))
		assertInvalidConstructor(t, newList(ie.NewCTAG(0, 0, 0, 0), nil, mac))
		assertInvalidConstructor(t, newList(nil, ie.NewSTAG(8, 0, 0, 0), mac))
		assertInvalidConstructor(t, newList(ie.New(ie.CTAG, []byte{0, 0, 0}), nil, mac))
		assertInvalidConstructor(t, newList(nil, ie.New(ie.STAG, []byte{1}), mac))
	}
	for _, f := range []handwrittenFields{&ie.MACAddressesDetectedFields{}, &ie.MACAddressesRemovedFields{}} {
		for _, b := range [][]byte{{0, 0, 0}, {1, 0, 1, 2, 3, 4, 5, 1, 255, 0}, {1, 0, 1, 2, 3, 4, 5, 0, 3, 0, 0, 0}} {
			if err := f.UnmarshalBinary(b); err == nil {
				t.Errorf("%T accepted %x", f, b)
			}
		}
	}
	for _, v := range []byte{64, 128} {
		if _, e := ie.ParseOuterHeaderCreationFields([]byte{v, 0, 0, 0, 0}); !errors.Is(e, ie.ErrInvalidValue) {
			t.Fatal(v, e)
		}
		assertInvalidConstructor(t, ie.NewOuterHeaderCreation(uint16(v)<<8, 0, "", "", 0, 0, 0))
	}
}

func TestStrictNamesAndHTTPFields(t *testing.T) {
	for _, name := range []string{"", ".", "abc.example."} {
		assertInvalidConstructor(t, ie.NewSMFSetID(name))
		assertInvalidConstructor(t, ie.NewAPNDNN(name))
	}
	assertInvalidConstructor(t, ie.NewAPNDNN("internet"))
	for _, raw := range [][]byte{nil, {0}, {1, 'a', 1, 'b', 0}} {
		if _, e := ie.New(ie.SMFSetID, append([]byte{0}, raw...)).SMFSetID(); e == nil {
			t.Error(raw)
		}
		if _, e := ie.New(ie.APNDNN, raw).APNDNN(); e == nil {
			t.Error(raw)
		}
	}
	for _, raw := range [][]byte{{1, 'a'}, {3, 'a', '.', 'b'}} {
		if _, e := ie.New(ie.APNDNN, raw).APNDNN(); e == nil {
			t.Error(raw)
		}
	}
	for _, name := range []string{"", "a:b", "bad name", "a\tb", "\xff"} {
		assertInvalidConstructor(t, ie.NewHeaderEnrichment(0, name, "v"))
		b := append([]byte{0, byte(len(name))}, name...)
		if _, e := ie.ParseHeaderEnrichmentFields(append(b, 0)); !errors.Is(e, ie.ErrInvalidValue) {
			t.Fatal(name, e)
		}
	}
	for _, c := range []byte{'\r', '\n', 0} {
		assertInvalidConstructor(t, ie.NewHeaderEnrichment(0, "A", string(c)))
		if _, e := ie.ParseHeaderEnrichmentFields([]byte{0, 1, 'A', 1, c}); !errors.Is(e, ie.ErrInvalidValue) {
			t.Fatal(c, e)
		}
	}
	for _, typ := range []byte{1, 32, 128} {
		assertInvalidConstructor(t, ie.NewHeaderEnrichment(typ, "A", "x"))
	}
	if _, e := ie.ParseHeaderEnrichmentFields([]byte{1, 1, 'A', 0}); !errors.Is(e, ie.ErrInvalidValue) {
		t.Fatal(e)
	}
	const name = "X-!#$%&'*+-.^_\x60|~012"
	item := ie.NewHeaderEnrichment(0, name, "a b")
	if len(item.Payload) == 0 {
		t.Fatal("valid token rejected")
	}
	item.Payload[0] = 0xe0
	if f, e := item.HeaderEnrichment(); e != nil || f.HeaderType != 0 || f.HeaderFieldName != name {
		t.Fatal(f, e)
	}
}
