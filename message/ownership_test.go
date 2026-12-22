package message

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func overwrite(b []byte) {
	for k := range b {
		b[k] = 0xff
	}
}

func TestOwnedMessages(t *testing.T) {
	opts := ParseOptions{IE: ie.DecodeOptions{CopyInput: true}}
	group := ie.NewCreatePDR(ie.NewPDI(ie.NewNetworkInstance("private")))
	opaque := ie.New(ie.CreatePDR, []byte{0, 19, 0, 4, 1})
	unknown := ie.New(713, []byte{3, 4, 5})
	for _, m := range append(catalogueMessages(group, opaque, unknown), NewGeneric(205, 42, 1, group, opaque, unknown)) {
		t.Run(m.MessageTypeName(), func(t *testing.T) {
			wire, err := MarshalDatagram(m)
			if err != nil {
				t.Fatal(err)
			}
			check := func(got Message, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				encoded, err := MarshalDatagram(got)
				if err != nil || !bytes.Equal(encoded, wire) {
					t.Fatal("changed frame", err)
				}
				h := got.(interface{ messageHeader() *Header }).messageHeader()
				if !bytes.Equal(h.Payload, wire[h.headerLen():]) {
					t.Fatal("header payload changed")
				}
				if len(h.Payload) > 0 {
					ies := OrderedIEs(got)
					if len(ies) != 3 || !ies[0].Equal(group) || ies[1].ChildIEs != nil || !ies[1].Equal(opaque) || !ies[2].Equal(unknown) {
						t.Fatal(ies)
					}
					if &ies[2].Payload[0] != &h.Payload[len(h.Payload)-3] {
						t.Fatal("extra payload copy")
					}
				}
			}
			input := bytes.Clone(wire)
			err = m.UnmarshalBinary(input)
			overwrite(input)
			check(m, err)
			input = bytes.Clone(wire)
			parsed, err := opts.Parse(input)
			overwrite(input)
			check(parsed, err)
			input = bytes.Clone(wire)
			var h Header
			err = h.UnmarshalBinary(input)
			overwrite(input)
			if err != nil || !bytes.Equal(h.Payload, wire[h.headerLen():]) {
				t.Fatal(err)
			}
		})
	}
}

func TestDatagramOwnership(t *testing.T) {
	first := policyFrame(MsgTypeSessionModificationRequest, policyIE(ie.CreatePDR, []byte{0, 19}))
	first[0] |= 4
	bad := policyFrame(MsgTypeSessionDeletionRequest, []byte{0, 19, 0, 5})
	wire := append(bytes.Clone(first), bad...)
	opts := ParseOptions{IE: ie.DecodeOptions{CopyInput: true}}
	ms, err := opts.ParseDatagram(wire)
	overwrite(wire)
	var failure *DatagramError
	if len(ms) != 1 || !errors.As(err, &failure) || failure.Index != 1 || !bytes.Equal(failure.Header.Payload, bad[16:]) {
		t.Fatal(ms, err)
	}
	if !bytes.Equal(ms[0].(*SessionModificationRequest).Payload, first[16:]) || !bytes.Equal(OrderedIEs(ms[0])[0].Payload, []byte{0, 19}) {
		t.Fatal("changed opaque group")
	}
}

func TestBorrowedMessagePaths(t *testing.T) {
	b := policyFrame(MsgTypeHeartbeatRequest, policyIE(ie.Cause, []byte{1}))
	h, err := ParseHeader(b)
	if err != nil || &h.Payload[0] != &b[8] {
		t.Fatal(err)
	}
	m, e1 := Parse(b)
	ms, e2 := ParseDatagram(b)
	typed, e3 := ParseHeartbeatRequest(b)
	g, e4 := ParseGeneric(b)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		t.Fatal(e1, e2, e3, e4)
	}
	for _, v := range []Message{m, ms[0], typed, g} {
		if &OrderedIEs(v)[0].Payload[0] != &b[12] {
			t.Fatalf("%T copied", v)
		}
	}
}

func TestParseBudgets(t *testing.T) {
	m := NewSessionModificationRequest(4, 5, ie.NewCreatePDR(ie.NewPDRID(1)))
	wire, err := MarshalDatagram(m, m, m)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		opts     ParseOptions
		resource string
	}{
		{ParseOptions{MaxFrames: 1}, "frame count"},
		{ParseOptions{IE: ie.DecodeOptions{MaxIEs: 3}}, "IE count"},
	} {
		ms, err := tc.opts.ParseDatagram(wire)
		var failures DatagramErrors
		var limit *ie.LimitError
		if len(ms) != 1 || !errors.As(err, &failures) || len(failures) != 1 || failures[0].Index != 1 || failures[0].Offset != m.MarshalLen() || !errors.As(failures[0], &limit) || limit.Resource != tc.resource {
			t.Fatal(ms, err)
		}
	}
	opts := ParseOptions{MaxFrames: 3, IE: ie.DecodeOptions{MaxIEs: 6}}
	if ms, err := opts.ParseDatagram(wire); err != nil || len(ms) != 3 {
		t.Fatal(ms, err)
	}
	for _, o := range []ParseOptions{{MaxFrames: -1}, {IE: ie.DecodeOptions{MaxGroupedDepth: -1}}, {IE: ie.DecodeOptions{MaxIEs: -1}}} {
		_, e1 := o.Parse(nil)
		_, e2 := o.ParseDatagram(nil)
		if !errors.Is(e1, ie.ErrInvalidValue) || !errors.Is(e2, ie.ErrInvalidValue) {
			t.Fatal(e1, e2)
		}
	}
}

func TestStrictAndFailedFrameBudgets(t *testing.T) {
	malformed := policyFrame(MsgTypeSessionReportRequest, policyIE(ie.CreatePDR, []byte{0, 19, 0, 2}))
	strict := ParseOptions{StrictGrouped: true}
	_, err := strict.Parse(malformed)
	var de *ie.DecodeError
	if !errors.As(err, &de) || !de.HasLocation || de.Offset != 20 || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
	malformed[0] |= 4
	tail := policyFrame(MsgTypeSessionDeletionRequest, policyIE(ie.Cause, []byte{1}))
	wire := append(malformed, tail...)
	for _, opts := range []ParseOptions{{StrictGrouped: true, MaxFrames: 1}, {StrictGrouped: true, IE: ie.DecodeOptions{MaxIEs: 2}}} {
		ms, err := opts.ParseDatagram(wire)
		var failures DatagramErrors
		if len(ms) != 0 || !errors.As(err, &failures) || len(failures) != 2 || !errors.Is(failures[1], ie.ErrLimitExceeded) {
			t.Fatal(ms, err)
		}
	}
	ms, err := strict.ParseDatagram(wire)
	if len(ms) != 1 || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(ms, err)
	}
	ms, err = (ParseOptions{IE: ie.DecodeOptions{MaxIEs: 2}}).ParseDatagram(wire)
	if len(ms) != 1 || !errors.Is(err, ie.ErrLimitExceeded) {
		t.Fatal(ms, err)
	}
}
