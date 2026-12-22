package ie_test

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func callHelpers(i *ie.IE) {
	v := reflect.ValueOf(i)
	for m := 0; m < v.NumMethod(); m++ {
		method := v.Method(m)
		if method.Type().NumIn() == 0 {
			method.Call(nil)
		}
	}
}

// TS 29.244 V20.2.0 clause 8.1.1 forbids sending enterprise ID 10415.
// Raw parsing deliberately retains it for inspection.
func forbiddenVendor(i *ie.IE) *ie.IE {
	if i.IsVendorSpecific() && i.EnterpriseID == 10415 {
		return i
	}
	for _, child := range i.ChildIEs {
		if bad := forbiddenVendor(child); bad != nil {
			return bad
		}
	}
	return nil
}

func checkVendorError(t *testing.T, bad *ie.IE, err error) {
	t.Helper()
	var enc *ie.EncodeError
	if !errors.As(err, &enc) || enc.Type != bad.Type || !errors.Is(enc, ie.ErrInvalidValue) {
		t.Fatalf("want ErrInvalidValue for vendor type %d, got %v", bad.Type, err)
	}
}

func replayIE(t *testing.T, i *ie.IE) []byte {
	t.Helper()
	out, err := i.Marshal()
	if bad := forbiddenVendor(i); bad != nil {
		checkVendorError(t, bad, err)
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func FuzzParse(f *testing.F) {
	for _, v := range ieVectors() {
		f.Add(v.serialized)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		i, err := ie.Parse(b)
		if err != nil {
			return
		}
		callHelpers(i)
		if out := replayIE(t, i); out != nil && !bytes.Equal(out, b) {
			t.Fatal("successful IE decode changed wire bytes")
		}
	})
}

func FuzzParseMultiIEs(f *testing.F) {
	for _, v := range ieVectors() {
		f.Add(v.serialized)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		ies, err := ie.ParseMultiIEs(b)
		if err != nil {
			return
		}
		var out []byte
		for _, i := range ies {
			callHelpers(i)
			v := replayIE(t, i)
			if v == nil {
				return
			}
			out = append(out, v...)
		}
		if !bytes.Equal(out, b) {
			t.Fatal("successful IE list decode changed wire bytes")
		}
	})
}

func FuzzValueAs(f *testing.F) {
	f.Add(uint16(ie.SDFFilter), []byte{1, 0, 255, 255, 0})
	for _, v := range ieVectors() {
		f.Add(uint16(v.structured.Type), v.serialized[4:])
	}
	f.Fuzz(func(t *testing.T, typ uint16, b []byte) {
		i := ie.New(ie.IEType(typ), b)
		callHelpers(i)
		out, err := i.Marshal()
		if err != nil {
			return
		}
		decoded, err := ie.Parse(out)
		if err != nil {
			return
		} // raw grouped payloads may be malformed
		if again := replayIE(t, decoded); again != nil && !bytes.Equal(out, again) {
			t.Fatal("raw IE round trip changed bytes")
		}
	})
}

func FuzzFields(f *testing.F) {
	f.Add([]byte{1, 0, 255, 255, 0})
	f.Add([]byte{7, 3, 0x21, 0x43, 0x65, 8, 0x21, 0x43, 0x65, 0x87, 0x09, 0x21, 0x43, 0x65, 1, 0xf1})
	for _, v := range ieVectors() {
		f.Add(v.serialized[4:])
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		for _, parse := range fieldParsers {
			values := reflect.ValueOf(parse).Call([]reflect.Value{reflect.ValueOf(b)})
			if !values[1].IsNil() {
				continue
			}
			fields := values[0].Interface().(interface {
				MarshalTo([]byte) error
				MarshalLen() int
			})
			if err := fields.MarshalTo(make([]byte, fields.MarshalLen())); err != nil {
				continue
			}
			if n := fields.MarshalLen(); n > 0 {
				if err := fields.MarshalTo(make([]byte, n-1)); err == nil {
					t.Fatal("accepted short fields buffer")
				}
			}
		}
	})
}
