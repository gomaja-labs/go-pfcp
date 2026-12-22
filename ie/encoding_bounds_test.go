package ie_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func TestRateAndSliceWidths(t *testing.T) {
	const maxRate = 1<<40 - 1
	for _, tc := range []struct {
		typ    ie.IEType
		makeIE func(uint64, uint64) *ie.IE
		ul, dl func(*ie.IE) (uint64, error)
	}{
		{ie.MBR, ie.NewMBR, (*ie.IE).MBRUL, (*ie.IE).MBRDL},
		{ie.GBR, ie.NewGBR, (*ie.IE).GBRUL, (*ie.IE).GBRDL},
	} {
		for _, n := range []uint64{0, 1, 1 << 32, maxRate - 1, maxRate} {
			i := tc.makeIE(n, maxRate-n)
			ul, e1 := tc.ul(i)
			dl, e2 := tc.dl(i)
			if e1 != nil || e2 != nil || ul != n || dl != maxRate-n {
				t.Fatalf("%v %x: %x %x %v %v", tc.typ, n, ul, dl, e1, e2)
			}
		}
		for _, n := range []uint64{1 << 40, ^uint64(0)} {
			assertNewIEInvalid(t, tc.makeIE(n, 0), tc.typ)
			assertNewIEInvalid(t, tc.makeIE(0, n), tc.typ)
		}
	}
	for _, sd := range []uint32{0, 1, 0xfffffe, 0xffffff} {
		if got, err := ie.NewSNSSAI(7, sd).SD(); err != nil || got != sd {
			t.Fatal(got, err)
		}
	}
	for _, sd := range []uint32{1 << 24, ^uint32(0)} {
		assertNewIEInvalid(t, ie.NewSNSSAI(7, sd), ie.SNSSAI)
	}
}

// TS 29.244 V20.2.0 Tables 8.2.7-1 and 8.2.7-2.
func TestGateStatusAllOctets(t *testing.T) {
	for b := range 256 {
		if b > 1 {
			assertNewIEInvalid(t, ie.NewGateStatus(byte(b), 0), ie.GateStatus)
			assertNewIEInvalid(t, ie.NewGateStatus(0, byte(b)), ie.GateStatus)
		}
		i := ie.New(ie.GateStatus, []byte{byte(b)})
		var wantUL, wantDL uint8
		if b&12 != 0 {
			wantUL = 1
		}
		if b&3 != 0 {
			wantDL = 1
		}
		got, e := i.GateStatus()
		ul, e1 := i.GateStatusUL()
		dl, e2 := i.GateStatusDL()
		u, d, e3 := i.GateStatusULDL()
		if e != nil || e1 != nil || e2 != nil || e3 != nil || got != wantUL<<2|wantDL || ul != wantUL || dl != wantDL || u != ul || d != dl {
			t.Fatalf("%02x: %02x %d/%d %d/%d", b, got, ul, dl, u, d)
		}
	}
}

func TestStrictPFCPNames(t *testing.T) {
	for _, name := range []string{"", ".", "host.", "a..b"} {
		assertNewIEInvalid(t, ie.NewSMFSetID(name), ie.SMFSetID)
		assertNewIEInvalid(t, ie.NewNodeIDFQDN(name), ie.NodeID)
	}
	for _, raw := range [][]byte{{0}, {1, 'a', 0}, {3, 'a', '.', 'b'}} {
		if _, err := ie.New(ie.SMFSetID, append([]byte{0}, raw...)).SMFSetID(); !errors.Is(err, ie.ErrMalformed) {
			t.Fatal(raw, err)
		}
		if _, err := ie.New(ie.NodeID, append([]byte{2}, raw...)).NodeID(); !errors.Is(err, ie.ErrMalformed) {
			t.Fatal(raw, err)
		}
	}
	if _, err := ie.New(ie.NetworkInstance, []byte{3, 'a', '.', 'b'}).NetworkInstanceFQDN(); !errors.Is(err, ie.ErrMalformed) {
		t.Fatal(err)
	}
}

func checkIEEncodeFailure(t *testing.T, i *ie.IE, cause error) {
	t.Helper()
	n := i.MarshalLen()
	dst := bytes.Repeat([]byte{0xa5}, n)
	before := bytes.Clone(dst)
	b, e := i.Marshal()
	if b != nil {
		t.Fatal("unexpected output")
	}
	for _, err := range []error{e, i.MarshalTo(dst), i.MarshalTo(nil)} {
		var enc *ie.EncodeError
		if !errors.As(err, &enc) || !errors.Is(err, cause) {
			t.Fatalf("expected EncodeError wrapping %v, got %v", cause, err)
		}
	}
	if !bytes.Equal(dst, before) {
		t.Fatal("destination modified")
	}
}

func TestVendorRevalidation(t *testing.T) {
	for _, v := range []*ie.IE{ie.NewVendorSpecificIE(0x8001, 1, nil), ie.NewVendorSpecificGroupedIE(0x8002, 1, ie.NewCause(1)), ie.New(0x8003, nil)} {
		if _, e := v.Marshal(); e != nil {
			t.Fatal(e)
		}
		v.EnterpriseID = 10415
		checkIEEncodeFailure(t, v, ie.ErrInvalidValue)
		checkIEEncodeFailure(t, ie.NewCreatePDR(v), ie.ErrInvalidValue)
		v.EnterpriseID = 42
		if _, e := v.Marshal(); e != nil {
			t.Fatal(e)
		}
	}
}

func TestGroupedEncodingGraph(t *testing.T) {
	chain := ie.NewPDRID(1)
	for range 16 {
		chain = ie.NewCreatePDR(chain)
	}
	if b, err := chain.Marshal(); err != nil || !bytes.Equal(b, nestedCreatePDR(16)) {
		t.Fatal(b, err)
	}
	checkIEEncodeFailure(t, ie.NewCreatePDR(chain), ie.ErrNestingTooDeep)
	self := ie.NewCreatePDR()
	self.ChildIEs = []*ie.IE{self}
	checkIEEncodeFailure(t, self, ie.ErrInvalidValue)
	a := ie.NewCreatePDR()
	b := ie.NewCreatePDR(a)
	a.ChildIEs = []*ie.IE{nil, b}
	checkIEEncodeFailure(t, b, ie.ErrInvalidValue)
	for _, tc := range []struct {
		child *ie.IE
		cause error
	}{{chain, ie.ErrNestingTooDeep}, {b, ie.ErrInvalidValue}} {
		f := &ie.CreatePDRFields{OtherIEs: []*ie.IE{tc.child}}
		var enc *ie.EncodeError
		if err := f.MarshalTo(make([]byte, f.MarshalLen())); !errors.As(err, &enc) || !errors.Is(err, tc.cause) {
			t.Fatal(err)
		}
	}
	shared := ie.NewCreatePDR(ie.NewPDRID(1))
	dag := ie.NewCreatePDR(ie.NewCreatePDR(shared), ie.NewCreatePDR(shared))
	got, err := dag.Marshal()
	if err != nil || len(got) != dag.MarshalLen() || !bytes.Equal(got[4:], bytes.Repeat(nestedCreatePDR(2), 2)) {
		t.Fatalf("shared group: %x %v", got, err)
	}
	if err := dag.MarshalTo(make([]byte, len(got)-1)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatal(err)
	}
	for _, oversize := range []*ie.IE{ie.New(ie.Cause, make([]byte, 65536)), ie.NewVendorSpecificIE(0x8001, 1, make([]byte, 65534)), ie.NewCreatePDR(ie.New(ie.Cause, make([]byte, 65532)))} {
		if err := oversize.MarshalTo(nil); !errors.Is(err, ie.ErrInvalidLength) {
			t.Fatal(err)
		}
	}
}
