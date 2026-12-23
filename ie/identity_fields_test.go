package ie_test

import (
	"bytes"
	"errors"
	"io"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
	identity "github.com/gomaja/go-3gpp-identity"
	"github.com/gomaja/go-tbcd"
)

// TS 29.244 V20.2.0 clause 8.2.108.
func TestTraceInformationWire(t *testing.T) {
	for _, tc := range []struct {
		plmn   identity.PLMN
		prefix []byte
		ip     netip.Addr
	}{
		{identity.PLMN{MCC: "001", MNC: "01"}, []byte{0, 0xf1, 0x10}, netip.MustParseAddr("192.0.2.1")},
		{identity.PLMN{MCC: "310", MNC: "260"}, []byte{0x13, 0, 0x62}, netip.MustParseAddr("2001:db8::1")},
	} {
		f := ie.NewTraceInformationFields(tc.plmn, [3]byte{0xff, 0, 1}, []byte{3}, 2, []byte{4, 5}, tc.ip)
		want := append(tc.prefix, 0xff, 0, 1, 1, 3, 2, 2, 4, 5, byte(len(tc.ip.AsSlice())))
		want = append(want, tc.ip.AsSlice()...)
		checkFieldBuffers(t, f, want)
		got, err := ie.ParseTraceInformationFields(want)
		if err != nil || !reflect.DeepEqual(got, f) {
			t.Fatal(got, err)
		}
		for n := range len(want) {
			if err := got.UnmarshalBinary(want[:n]); !errors.Is(err, io.ErrUnexpectedEOF) || !reflect.DeepEqual(got, f) {
				t.Fatal(n, got, err)
			}
		}
		for width := range 256 {
			if width == 4 || width == 16 {
				continue
			}
			bad := make([]byte, 13+width)
			copy(bad, want)
			bad[12] = byte(width)
			if err := got.UnmarshalBinary(bad); !errors.Is(err, ie.ErrInvalidLength) || !reflect.DeepEqual(got, f) {
				t.Fatal(width, got, err)
			}
		}
		want[0] = 0xfa
		if err := got.UnmarshalBinary(want); !errors.Is(err, identity.ErrPLMNIdentityDigits) || !reflect.DeepEqual(got, f) {
			t.Fatal(got, err)
		}
		f.TriggeringEvents = make([]byte, 255)
		f.ListOfInterfaces = make([]byte, 255)
		b, err := f.Marshal()
		if err != nil || b[6] != 255 || b[263] != 255 {
			t.Fatal(err)
		}
	}
}

func TestTraceInformationSendErrors(t *testing.T) {
	plmn := identity.PLMN{MCC: "001", MNC: "01"}
	ip := netip.MustParseAddr("192.0.2.1")
	id := [3]byte{1, 2, 3}
	for _, addr := range []netip.Addr{{}, netip.MustParseAddr("::ffff:192.0.2.1"), netip.MustParseAddr("fe80::1%lo0")} {
		assertNewIEInvalid(t, ie.NewTraceInformation(plmn, id, nil, 0, nil, addr), ie.TraceInformation)
	}
	for _, v := range [][2]int{{256, 0}, {0, 256}} {
		i := ie.NewTraceInformation(plmn, id, make([]byte, v[0]), 0, make([]byte, v[1]), ip)
		assertNewIEInvalid(t, i, ie.TraceInformation)
		if _, err := i.Marshal(); !errors.Is(err, ie.ErrInvalidLength) {
			t.Fatal(err)
		}
	}
	plmn.MNC = "0a"
	i := ie.NewTraceInformation(plmn, id, nil, 0, nil, ip)
	assertNewIEInvalid(t, i, ie.TraceInformation)
	if _, err := i.Marshal(); !errors.Is(err, identity.ErrNotDigits) {
		t.Fatal(err)
	}
}

// TS 29.244 V20.2.0 clause 8.2.101. An IMEISV ending in 99 is
// retained on receive, and the IMEI field is not a Luhn check.
func TestUserIDWire(t *testing.T) {
	f := ie.UserIDFields{Flags: 15, IMSI: "001010", IMEI: "123456789012345", MSISDN: "7", NAI: "é"}
	want := []byte{15, 3, 0x00, 0x01, 0x01, 8, 0x21, 0x43, 0x65, 0x87, 0x09, 0x21, 0x43, 0xf5, 1, 0xf7, 2, 0xc3, 0xa9}
	checkFieldBuffers(t, &f, want)
	raw := bytes.Clone(want)
	raw[0] |= 0x80
	got, err := ie.ParseUserIDFields(raw)
	if err != nil || *got != f {
		t.Fatal(got, err)
	}
	for n := range len(raw) {
		if err := got.UnmarshalBinary(raw[:n]); !errors.Is(err, io.ErrUnexpectedEOF) || *got != f {
			t.Fatal(n, got, err)
		}
	}
	sv := []byte{2, 8, 0x21, 0x43, 0x65, 0x87, 0x09, 0x21, 0x43, 0x99}
	if err := got.UnmarshalBinary(sv); err != nil || *got != (ie.UserIDFields{Flags: 2, IMEI: "1234567890123499"}) {
		t.Fatal(got, err)
	}
	f.IMSI = "123456789012345"
	f.IMEI = "1234567890123456"
	f.MSISDN = "123456789012345"
	f.NAI = strings.Repeat("x", 255)
	f.Flags = 127
	f.SUPI = "gli-123"
	f.GPSI = "extid-a@example"
	f.PEI = "eui-01-02-03-04-05-06-07-08"
	if got, err := ie.NewUserIDFromFields(&f).UserID(); err != nil || *got != f {
		t.Fatal(got, err)
	}
}

func TestUserIDMalformedWire(t *testing.T) {
	original := ie.UserIDFields{Flags: 8, NAI: "unchanged"}
	f := original
	for _, b := range [][]byte{
		{0}, {0x80}, {8, 0}, {16, 0}, {32, 0}, {64, 0}, {8, 1, 0xff},
		{1, 3, 0x21, 0x43, 0xf5}, {1, 8, 0, 0, 0, 0, 0, 0, 0, 0},
		{2, 7, 0, 0, 0, 0, 0, 0, 0}, {2, 9, 0, 0, 0, 0, 0, 0, 0, 0, 0xff},
		{4, 8, 0, 0, 0, 0, 0, 0, 0, 0},
		{1, 4, 0x21, 0x43, 0x65, 0xff}, {1, 3, 0x21, 0x43, 0xa5}, {2, 8, 0, 0, 0, 0, 0, 0, 0, 0x1b},
		{4, 1, 0xfa}, {4, 1, 0xfb}, {4, 1, 0xfc}, {4, 1, 0xfd}, {4, 1, 0xfe},
	} {
		if err := f.UnmarshalBinary(b); !errors.Is(err, ie.ErrInvalidValue) || f != original {
			t.Fatalf("%x: %v %v", b, f, err)
		}
	}
	// Empty fields and trailing filler octets return the bare PFCP sentinel.
	for _, b := range [][]byte{
		{1, 0}, {2, 0}, {4, 0}, {4, 1, 0xff}, {4, 2, 0xf1, 0xff}, {4, 2, 0x21, 0xff},
	} {
		err := f.UnmarshalBinary(b)
		if !errors.Is(err, ie.ErrInvalidValue) || errors.Unwrap(err) != nil || errors.Is(err, tbcd.ErrFillerOctet) || f != original {
			t.Fatalf("%x: %v %v", b, f, err)
		}
	}
	for _, b := range [][]byte{{4, 1, 0x1f}, {4, 2, 0xf1, 0x32}, {4, 3, 0xff, 0x21, 0xff}, {1, 3, 0x21, 0xf3, 0x65}} {
		if err := f.UnmarshalBinary(b); !errors.Is(err, ie.ErrInvalidValue) || !errors.Is(err, tbcd.ErrMisplacedFiller) || f != original {
			t.Fatal(b, err)
		}
	}
}

func TestUserIDSendErrors(t *testing.T) {
	for _, f := range []ie.UserIDFields{
		{}, {Flags: 0x84, MSISDN: "1"}, {Flags: 1}, {Flags: 2}, {Flags: 4}, {Flags: 8},
		{Flags: 1, IMSI: "12345"}, {Flags: 1, IMSI: "1234567890123456"},
		{Flags: 2, IMEI: "12345678901234"}, {Flags: 2, IMEI: "12345678901234567"},
		{Flags: 4, MSISDN: "+123"}, {Flags: 4, MSISDN: "1234567890123456"}, {Flags: 8, NAI: "\xff"},
		{Flags: 8, NAI: "x", IMSI: "123456"}, {Flags: 8, NAI: "x", IMEI: "123456789012345"}, {Flags: 8, NAI: "x", MSISDN: "1"},
		{Flags: 4, MSISDN: "1", NAI: "x"}, {Flags: 4, MSISDN: "1", SUPI: "gci-a"}, {Flags: 4, MSISDN: "1", GPSI: "extid-a@b"}, {Flags: 4, MSISDN: "1", PEI: "mac-01-02-03-04-05-06"},
		{Flags: 16, SUPI: "gci-"}, {Flags: 32, GPSI: "extid-a@@b"}, {Flags: 64, PEI: "mac-01-02"},
	} {
		assertNewIEInvalid(t, ie.NewUserIDFromFields(&f), ie.UserID)
	}
	for _, c := range "abcdefABCDEF*#" {
		for _, i := range []*ie.IE{
			ie.NewUserID(1, "12345"+string(c), "", "", ""),
			ie.NewUserID(2, "", "12345678901234"+string(c), "", ""),
			ie.NewUserID(4, "", "", string(c), ""),
		} {
			assertNewIEInvalid(t, i, ie.UserID)
		}
	}
	oversized := strings.Repeat("a", 256)
	for _, f := range []ie.UserIDFields{{Flags: 8, NAI: oversized}, {Flags: 16, SUPI: oversized}, {Flags: 32, GPSI: oversized}, {Flags: 64, PEI: oversized}} {
		i := ie.NewUserIDFromFields(&f)
		assertNewIEInvalid(t, i, ie.UserID)
		if _, err := i.Marshal(); !errors.Is(err, ie.ErrInvalidLength) {
			t.Fatal(err)
		}
	}
	if _, err := ie.NewUserID(1, "12345", "", "", "").Marshal(); !errors.Is(err, identity.ErrIMSILength) {
		t.Fatal(err)
	}
	if _, err := ie.NewUserID(2, "", "12345", "", "").Marshal(); !errors.Is(err, identity.ErrIMEILength) {
		t.Fatal(err)
	}
	if _, err := ie.NewUserIDFromFields(nil).Marshal(); !errors.Is(err, ie.ErrIENotFound) {
		t.Fatal(err)
	}
}

// TestIdentityErrorRedaction verifies safe text and machine-readable causes.
func TestIdentityErrorRedaction(t *testing.T) {
	_, userDecode := ie.ParseUserIDFields([]byte{4, 1, 0x1f})
	_, userEncode := ie.NewUserID(1, "X", "", "", "").Marshal()
	_, traceDecode := ie.ParseTraceInformationFields([]byte{0xfa, 0, 0, 0, 0, 0})
	_, traceEncode := ie.NewTraceInformation(identity.PLMN{MCC: "001", MNC: "0X"}, [3]byte{}, nil, 0, nil, netip.MustParseAddr("192.0.2.1")).Marshal()
	for _, tc := range []struct {
		err, cause     error
		classification string
	}{
		{userDecode, tbcd.ErrMisplacedFiller, "invalid user identity"},
		{userEncode, identity.ErrNotDigits, "invalid user identity"},
		{traceDecode, identity.ErrPLMNIdentityDigits, "invalid trace PLMN"},
		{traceEncode, identity.ErrNotDigits, "invalid trace PLMN"},
	} {
		if !errors.Is(tc.err, ie.ErrInvalidValue) || !errors.Is(tc.err, tc.cause) {
			t.Errorf("lost %v: %v", tc.cause, tc.err)
			continue
		}
		text := tc.err.Error()
		if !strings.HasSuffix(text, tc.classification) || strings.Contains(text, "X") || strings.Contains(strings.ToLower(text), "0x") {
			t.Errorf("unsafe diagnostic %q", text)
		}
	}
}
