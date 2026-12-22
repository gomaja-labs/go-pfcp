package ie_test

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func overwrite(b []byte) {
	for k := range b {
		b[k] = 0xff
	}
}

func TestOwnedIEs(t *testing.T) {
	opts := ie.DecodeOptions{CopyInput: true}
	for _, item := range []*ie.IE{
		ie.NewCause(1), ie.NewCreatePDR(ie.NewPDI(ie.NewNetworkInstance("example"))),
		ie.New(710, []byte{2, 3}), ie.NewVendorSpecificIE(0x8001, 22, []byte{5, 6}),
		ie.New(ie.FTEID, []byte{1}),
	} {
		wire, err := item.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		for _, decode := range []func([]byte) (*ie.IE, error){
			opts.Parse, func(b []byte) (*ie.IE, error) { var i ie.IE; err := i.UnmarshalBinary(b); return &i, err },
		} {
			input := bytes.Clone(wire)
			v, err := decode(input)
			overwrite(input)
			if err != nil || !v.Equal(item) {
				t.Fatalf("%s changed: %v", item, err)
			}
		}
	}
	var dst ie.IE
	if err := dst.UnmarshalBinary([]byte{0, 19, 0, 1, 1}); err != nil {
		t.Fatal(err)
	}
	bad := []byte{0, 1, 0, 2, 0, 19}
	err := dst.UnmarshalBinary(bad)
	overwrite(bad)
	if !errors.Is(err, ie.ErrInvalidLength) || !dst.Equal(ie.NewCause(1)) {
		t.Fatal("failed decode changed receiver", err)
	}
	for _, parse := range []func([]byte) ([]*ie.IE, error){opts.ParseMultiIEs, opts.ParseMessageIEs, func(b []byte) ([]*ie.IE, error) { return opts.ValueAsGrouped(ie.New(ie.CreatePDR, b)) }} {
		b := []byte{0, 19, 0, 1, 1, 0, 19, 0, 1, 2}
		got, err := parse(b)
		overwrite(b)
		if err != nil || len(got) != 2 || !got[0].Equal(ie.NewCause(1)) || !got[1].Equal(ie.NewCause(2)) {
			t.Fatal(got, err)
		}
	}
	b := []byte{0, 1, 0, 2, 0, 19}
	opaque, err := opts.ParseMessageIEs(b)
	overwrite(b)
	if err != nil || len(opaque) != 1 || opaque[0].ChildIEs != nil || !bytes.Equal(opaque[0].Payload, []byte{0, 19}) {
		t.Fatal(opaque, err)
	}
}

func TestFieldsOwnership(t *testing.T) {
	for _, tc := range catalogueGrouped() {
		f := tc.empty()
		want := []byte{2, 5, 0, 2, 1, 3}
		b := bytes.Clone(want)
		err := f.UnmarshalBinary(b)
		overwrite(b)
		if err != nil || !bytes.Equal(valueBytes(t, f), want) {
			t.Fatalf("%s: %v", tc.typ, err)
		}
	}
	for name, parse := range fieldParsers {
		typ := reflect.TypeOf(parse).Out(0).Elem()
		f, ok := reflect.New(typ).Interface().(handwrittenFields)
		if !ok {
			continue
		}
		t.Run(name, func(t *testing.T) {
			constructor := constructors["New"+strings.TrimSuffix(typ.Name(), "Fields")]
			want := callConstructor(constructor)[0].Interface().(*ie.IE).Payload
			b := bytes.Clone(want)
			err := f.UnmarshalBinary(b)
			overwrite(b)
			if err != nil {
				t.Fatal(err)
			}
			got, err := f.Marshal()
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("after input reuse: %x want %x (%v)", got, want, err)
			}
		})
	}
}

func TestBorrowedIEs(t *testing.T) {
	b := []byte{0, 1, 0, 5, 0, 19, 0, 1, 1}
	i, err := ie.Parse(b)
	if err != nil || &i.ChildIEs[0].Payload[0] != &b[8] {
		t.Fatal("parse copied", err)
	}
	c, err := (ie.DecodeOptions{CopyInput: true}).ValueAsGrouped(i)
	if err != nil || &c[0].Payload[0] == &b[8] {
		t.Fatal("existing children not copied", err)
	}
	v, err := ie.ParseCreatePDRFields(b[4:])
	if err != nil || &v.OtherIEs[0].Payload[0] != &b[8] {
		t.Fatal("fields copied", err)
	}
	ip := []byte{1, 0, 0, 0, 2, 192, 0, 2, 1}
	f, err := ie.ParseFTEIDFields(ip)
	if err != nil || &f.IPv4Address[0] != &ip[5] {
		t.Fatal(err)
	}
}

func TestDecodeBudgets(t *testing.T) {
	group := ie.NewCreatePDR(ie.NewPDI(ie.NewSourceInterface(1)), ie.NewPDRID(5))
	wire, err := group.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []ie.DecodeOptions{{MaxIEs: -1}, {MaxGroupedDepth: -1}} {
		_, e1 := opts.Parse(wire)
		_, e2 := opts.ParseMessageIEs(nil)
		_, e3 := opts.ValueAsGrouped(group)
		_, e4 := opts.ParseMultiIEs(nil)
		for _, e := range []error{e1, e2, e3, e4} {
			if !errors.Is(e, ie.ErrInvalidValue) {
				t.Fatal(e)
			}
		}
	}
	for _, tc := range []struct {
		opts     ie.DecodeOptions
		resource string
		typ      ie.IEType
	}{
		{ie.DecodeOptions{MaxIEs: 3}, "IE count", ie.PDRID},
		{ie.DecodeOptions{MaxGroupedDepth: 1}, "grouped depth", ie.PDI},
	} {
		_, e1 := tc.opts.ParseMessageIEs(wire)
		_, e2 := tc.opts.ParseMultiIEs(wire)
		_, e3 := tc.opts.Parse(wire)
		for _, e := range []error{e1, e2, e3} {
			var limit *ie.LimitError
			if !errors.As(e, &limit) || !errors.Is(e, ie.ErrLimitExceeded) || limit.Resource != tc.resource || limit.Type != tc.typ || !slices.Equal(limit.Path, []ie.IEType{ie.CreatePDR}) || e.Error() != limit.Error() {
				t.Fatal(e)
			}
		}
	}
	if _, err := (ie.DecodeOptions{MaxIEs: 4, MaxGroupedDepth: 2}).Parse(wire); err != nil {
		t.Fatal(err)
	}
	for _, i := range []*ie.IE{group, ie.New(ie.CreatePDR, wire[4:])} {
		if _, err := (ie.DecodeOptions{MaxIEs: 2}).ValueAsGrouped(i); !errors.Is(err, ie.ErrLimitExceeded) {
			t.Fatal(err)
		}
	}
	var limit *ie.LimitError
	if limit.Error() != "<nil>" || limit.Unwrap() != nil || errors.Is(limit, ie.ErrLimitExceeded) {
		t.Fatal("nil LimitError")
	}
}
