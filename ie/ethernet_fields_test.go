package ie_test

import (
	"bytes"
	"errors"
	"io"
	"net"
	"reflect"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func checkFieldBuffers(t *testing.T, f interface {
	MarshalLen() int
	MarshalTo([]byte) error
}, want []byte) {
	t.Helper()
	if f.MarshalLen() != len(want) {
		t.Fatalf("length %d, want %d", f.MarshalLen(), len(want))
	}
	for n := range len(want) {
		b := bytes.Repeat([]byte{0xaa}, len(want)+1)
		before := bytes.Clone(b)
		if err := f.MarshalTo(b[:n]); !errors.Is(err, io.ErrShortBuffer) || !bytes.Equal(b, before) {
			t.Fatalf("short destination %d: %x %v", n, b, err)
		}
	}
	b := bytes.Repeat([]byte{0xaa}, len(want)+1)
	if err := f.MarshalTo(b); err != nil || !bytes.Equal(b[:len(want)], want) || b[len(want)] != 0xaa {
		t.Fatalf("got %x, want %x: %v", b, want, err)
	}
}

func TestVLANSelectors(t *testing.T) {
	for _, newTag := range []func(uint8, uint8, uint8, uint16) *ie.IE{ie.NewCTAG, ie.NewSTAG} {
		for _, v := range []ie.CTAGFields{
			{}, {Flags: 8}, {Flags: 0x87}, {Flags: 7, PCP: 8}, {Flags: 7, DEIFlag: 2}, {Flags: 7, CVID: 4096},
			{Flags: 6, PCP: 1}, {Flags: 5, DEIFlag: 1}, {Flags: 3, CVID: 1},
		} {
			i := newTag(v.Flags, v.PCP, v.DEIFlag, v.CVID)
			assertNewIEInvalid(t, i, i.Type)
		}
		if b := newTag(7, 7, 1, 4095).Payload; !bytes.Equal(b, []byte{7, 255, 255}) {
			t.Fatal(b)
		}
	}
	for flags := range 256 {
		raw := []byte{byte(flags), 255, 255}
		c := ie.CTAGFields{Flags: 1, PCP: 5}
		s := ie.STAGFields(c)
		before := c
		ec, es := c.UnmarshalBinary(raw), s.UnmarshalBinary(raw)
		if flags&7 == 0 {
			if !errors.Is(ec, ie.ErrInvalidValue) || !errors.Is(es, ie.ErrInvalidValue) || c != before || ie.CTAGFields(s) != before {
				t.Fatal(flags, c, s, ec, es)
			}
			continue
		}
		want := ie.CTAGFields{Flags: byte(flags) & 7}
		if flags&1 != 0 {
			want.PCP = 7
		}
		if flags&2 != 0 {
			want.DEIFlag = 1
		}
		if flags&4 != 0 {
			want.CVID = 4095
		}
		if ec != nil || es != nil || c != want || ie.CTAGFields(s) != want {
			t.Fatal(flags, c, s, ec, es)
		}
	}
	checkFieldBuffers(t, ie.NewCTAGFields(7, 3, 1, 0xabc), []byte{7, 0xab, 0xbc})
	checkFieldBuffers(t, ie.NewSTAGFields(7, 3, 1, 0xabc), []byte{7, 0xab, 0xbc})
}

func TestMissingMACTags(t *testing.T) {
	mac := net.HardwareAddr{0, 1, 2, 3, 4, 5}
	for _, newList := range []func(*ie.IE, *ie.IE, ...net.HardwareAddr) *ie.IE{ie.NewMACAddressesDetected, ie.NewMACAddressesRemoved} {
		if c, err := newList(nil, ie.NewSTAG(1, 1, 0, 0), mac).CTAG(); c != nil || !errors.Is(err, ie.ErrIENotFound) {
			t.Fatal(c, err)
		}
		if s, err := newList(ie.NewCTAG(1, 1, 0, 0), nil, mac).STAG(); s != nil || !errors.Is(err, ie.ErrIENotFound) {
			t.Fatal(s, err)
		}
	}
}

func TestMACAddressSelection(t *testing.T) {
	mac := net.HardwareAddr{0, 1, 2, 3, 4, 5}
	for _, f := range []ie.MACAddressFields{
		{}, {Flags: 1}, {Flags: 1, SourceMACAddress: mac[:5]}, {Flags: 2, DestinationMACAddress: make([]byte, 7)},
		{Flags: 1, SourceMACAddress: mac, DestinationMACAddress: mac}, {Flags: 0x81, SourceMACAddress: mac},
		{Flags: 4, UpperSourceMACAddress: mac}, {Flags: 8, UpperDestinationMACAddress: mac},
		{Flags: 5, SourceMACAddress: mac}, {Flags: 10, DestinationMACAddress: mac},
	} {
		if err := f.MarshalTo(make([]byte, 25)); !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(f, err)
		}
		if _, err := f.Marshal(); !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(f, err)
		}
	}
	for _, i := range []*ie.IE{ie.NewMACAddress(nil, nil, nil, nil), ie.NewMACAddress(nil, nil, mac, nil), ie.NewMACAddress(mac, nil, nil, mac), ie.NewMACAddress(mac[:5], nil, nil, nil)} {
		assertNewIEInvalid(t, i, ie.MACAddress)
	}
	want := append([]byte{5}, bytes.Repeat(mac, 2)...)
	f := ie.NewMACAddressFields(mac, nil, mac, nil)
	checkFieldBuffers(t, f, want)
	raw := bytes.Clone(want)
	raw[0] |= 0xf0
	var got ie.MACAddressFields
	if e := got.UnmarshalBinary(raw); e != nil || !reflect.DeepEqual(&got, f) {
		t.Fatal(got, e)
	}
	for _, bad := range [][]byte{raw[:12], {0}, {4}, {8}, {0xf0}, {6}, {9}} {
		if err := got.UnmarshalBinary(bad); err == nil || !reflect.DeepEqual(&got, f) {
			t.Fatal(bad, err)
		}
	}
}
