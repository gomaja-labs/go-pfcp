package ie_test

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func TestIEErrorLocations(t *testing.T) {
	b := []byte{0, 1, 0, 13, 0, 2, 0, 9, 0, 21, 0, 1, 0, 0, 21, 0, 2}
	_, err := ie.Parse(b)
	var de *ie.DecodeError
	if !errors.As(err, &de) || !de.HasLocation || de.Occurrence != 1 || de.Offset != 13 || !strings.Contains(err.Error(), "21 (FTEID) at offset 13 (occurrence 1) in groups [CreatePDR(1) PDI(2)]") {
		t.Fatal(err)
	}
	bad := ie.NewFQDNIE(ie.NetworkInstance, "private..test")
	_, err = ie.NewCreatePDR(ie.NewPDI(ie.NewNetworkInstance("x"), bad)).Marshal()
	var enc *ie.EncodeError
	if !errors.As(err, &enc) || !enc.HasLocation || enc.Occurrence != 1 || enc.Offset != 13 || !slices.Equal(enc.Path, []ie.IEType{ie.CreatePDR, ie.PDI}) || strings.Contains(err.Error(), "private") || !strings.Contains(err.Error(), "22 (NetworkInstance)") || !strings.Contains(err.Error(), "13 octets") {
		t.Fatal(err)
	}
	for _, err := range []error{&ie.InvalidTypeError{Type: ie.FTEID}, &ie.DecodeError{Type: ie.FTEID}, &ie.EncodeError{Type: ie.FTEID}} {
		if strings.Contains(err.Error(), "offset") || !strings.Contains(err.Error(), "21 (FTEID)") {
			t.Fatal(err)
		}
	}
}

func TestIESummary(t *testing.T) {
	for _, tc := range []struct {
		i                 *ie.IE
		text, attr, value string
	}{
		{ie.NewCause(1), "Cause(19)=Request accepted (success)", "cause_name", ie.CauseName(1)},
		{ie.New(ie.Cause, []byte{1, 2}), "Cause(19)[len=2]", "len", "2"},
		{ie.New(ie.UserID, []byte("private")), "UserID(141)[len=7]", "len", "7"},
		{ie.NewCreatePDR(ie.NewPDRID(1)), "CreatePDR(1)[children=1]", "children", "1"},
		{ie.NewVendorSpecificIE(0x8001, 5, []byte("private")), "[eid=5]", "enterprise_id", "5"},
		{ie.NewFQDNIE(ie.NetworkInstance, "private..test"), "[invalid]", "invalid", "true"},
	} {
		v := tc.i.LogValue()
		if v.Kind() != slog.KindGroup || !strings.Contains(tc.i.String(), tc.text) || strings.Contains(tc.i.String()+v.String(), "private") {
			t.Fatal(tc.i, v)
		}
		attrs := map[string]string{}
		for _, a := range v.Group() {
			attrs[a.Key] = a.Value.String()
		}
		if attrs[tc.attr] != tc.value || attrs["name"] != tc.i.Type.String() || attrs["type"] == "" {
			t.Fatal(attrs)
		}
	}
}

func TestLeafEqualityAndGroupedAllocations(t *testing.T) {
	a, b := ie.NewCause(1), ie.NewCause(1)
	b.EnterpriseID = 17
	if n := testing.AllocsPerRun(100, func() {
		if !a.Equal(b) {
			panic("leaf mismatch")
		}
	}); n != 0 {
		t.Fatal(n)
	}
	v := ie.NewVendorSpecificIE(0x8001, 1, nil)
	if v.Equal(ie.NewVendorSpecificIE(0x8001, 2, nil)) || a.Equal(ie.NewCause(2)) {
		t.Fatal("unequal wire values")
	}
	group := ie.NewCreatePDR(ie.NewPDRID(1))
	wire, err := group.Marshal()
	if err != nil || !group.Equal(ie.New(ie.CreatePDR, wire[4:])) {
		t.Fatal("mixed raw/decoded comparison", err)
	}
	f, err := group.CreatePDR()
	if err != nil {
		t.Fatal(err)
	}
	dst := make([]byte, f.MarshalLen())
	n := testing.AllocsPerRun(100, func() {
		if f.MarshalLen() != len(dst) || f.MarshalTo(dst) != nil {
			panic("encoding failed")
		}
	})
	if n != 0 || !bytes.Equal(dst, wire[4:]) {
		t.Fatal(n, dst)
	}
}

func TestInvalidGraphEquality(t *testing.T) {
	a, b := ie.NewCreatePDR(), ie.NewCreatePDR()
	a.ChildIEs = []*ie.IE{a, ie.NewCause(1)}
	b.ChildIEs = []*ie.IE{b, ie.NewCause(1)}
	if !a.Equal(b) {
		t.Fatal("equal cycles differ")
	}
	b.ChildIEs[1] = ie.NewCause(2)
	if a.Equal(b) {
		t.Fatal("different children ignored after cycle")
	}
}

func TestExtraChildLocation(t *testing.T) {
	f := ie.CreatePDRFields{PDRID: ie.NewPDRID(1), OtherIEs: []*ie.IE{ie.NewFQDNIE(ie.PDRID, "bad..name")}}
	err := f.MarshalTo(nil)
	var enc *ie.EncodeError
	if !errors.As(err, &enc) || enc.Occurrence != 1 || enc.Offset != 6 {
		t.Fatal(err)
	}
}

// TestErrorFormattingCycles ensures diagnostics never invoke arbitrary causes.
func TestErrorFormattingCycles(t *testing.T) {
	enc, dec := &ie.EncodeError{}, &ie.DecodeError{}
	for _, cause := range []error{nil, (*ie.DecodeError)(nil), enc, dec, errors.New("private")} {
		enc.Err, dec.Err = cause, cause
		for _, err := range []error{enc, dec} {
			if s := err.Error(); s == "" || strings.Contains(s, "private") {
				t.Errorf("unexpected diagnostic %q", s)
			}
		}
	}
}
