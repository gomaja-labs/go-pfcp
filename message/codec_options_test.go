package message

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

type sizedMessage struct {
	Message
	size int
}

func (m sizedMessage) MarshalLen() int { return m.size }
func (m sizedMessage) MarshalTo(dst []byte) error {
	if cap(dst) != m.size || len(dst) != m.size {
		return io.ErrShortBuffer
	}
	return m.Message.MarshalTo(dst)
}

func TestMarshalDatagramTo(t *testing.T) {
	m := NewSessionDeletionRequest(11, 5)
	m.Flags |= 0x1c
	probe := sizedMessage{m, m.MarshalLen()}
	dst := bytes.Repeat([]byte{0xaa}, 33)
	n, err := MarshalDatagramTo(dst, probe, m)
	if err != nil || n != 32 || dst[0] != 0x25 || dst[16] != 0x21 || dst[n] != 0xaa || m.Flags != 0x3d {
		t.Fatal(dst, n, m.Flags, err)
	}
	if got, err := ParseDatagram(dst[:n]); err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	before := bytes.Clone(dst)
	if n, err := MarshalDatagramTo(dst[:31], m, m); n != 0 || !errors.Is(err, io.ErrShortBuffer) || !bytes.Equal(dst, before) {
		t.Fatal(n, err)
	}
	for _, tc := range []struct {
		ms  []Message
		err error
	}{
		{nil, ErrInvalidLength}, {[]Message{nil}, ErrNilMessage}, {[]Message{(*Generic)(nil)}, ErrNilMessage},
		{[]Message{sizedMessage{m, 7}}, ErrNilMessage}, {[]Message{sizedMessage{m, 65540}}, ErrInvalidLength},
		{[]Message{NewHeartbeatRequest(1), m}, ErrInvalidHeader},
	} {
		if _, err := MarshalDatagramTo(dst, tc.ms...); !errors.Is(err, tc.err) {
			t.Fatal(err)
		}
		if _, err := MarshalDatagram(tc.ms...); !errors.Is(err, tc.err) {
			t.Fatal(err)
		}
	}
	maxFrame := NewGeneric(200, 1, 1, ie.New(700, make([]byte, 65519)))
	if b, err := MarshalDatagram(maxFrame); err != nil || len(b) != 65539 {
		t.Fatal(len(b), err)
	}
}

func TestDirectMessageEncoding(t *testing.T) {
	for _, m := range append(catalogueMessages(ie.NewCause(1)), benchSession(true), benchSession(false), NewGeneric(201, 42, 1, ie.NewCause(1))) {
		dst := make([]byte, m.MarshalLen())
		n := testing.AllocsPerRun(25, func() {
			if m.MarshalLen() != len(dst) || m.MarshalTo(dst) != nil {
				panic("marshal failed")
			}
		})
		if n != 0 {
			t.Errorf("%T: %v allocations", m, n)
		}
		decoded, err := Parse(dst)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]byte, len(dst))
		n = testing.AllocsPerRun(25, func() {
			if decoded.MarshalTo(out) != nil {
				panic("decoded marshal failed")
			}
		})
		if n != 0 || !bytes.Equal(out, dst) {
			t.Errorf("decoded %T: %v allocations, equal=%t", m, n, bytes.Equal(out, dst))
		}
	}
	m := NewSessionDeletionRequest(1, 2, ie.NewCause(1))
	dst := make([]byte, 2*m.MarshalLen())
	if n := testing.AllocsPerRun(50, func() {
		if _, err := MarshalDatagramTo(dst, m, m); err != nil {
			panic(err)
		}
	}); n != 0 {
		t.Fatal(n)
	}
	if n := testing.AllocsPerRun(50, func() {
		if _, err := MarshalDatagram(m, m); err != nil {
			panic(err)
		}
	}); n != 1 {
		t.Fatal(n)
	}
}

func TestOrderedIEsAndEdits(t *testing.T) {
	if OrderedIEs(nil) != nil || OrderedIEs((*Generic)(nil)) != nil || OrderedIEs(NewVersionNotSupportedResponse(1)) != nil {
		t.Fatal("unexpected IEs")
	}
	a, b := ie.NewCreatePDR(ie.NewPDRID(1)), ie.NewCreatePDR(ie.NewPDRID(2))
	extra := ie.New(700, []byte{4})
	g := NewGeneric(MsgTypeSessionEstablishmentRequest, 0, 1, a, extra, b)
	wire, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	g.Payload = wire[16:]
	ies := []*ie.IE{nil, a, extra, nil, b}
	if n := testing.AllocsPerRun(50, func() {
		if got := orderedIEs(g.Header, ies); &got[0] != &ies[0] {
			panic("ordered input copied")
		}
	}); n != 0 {
		t.Fatal(n)
	}
	out := OrderedIEs(g)
	out[0] = nil
	if g.OtherIEs[0] != a {
		t.Fatal("aliased slice")
	}
	m, err := ParseSessionEstablishmentRequest(wire)
	if err != nil {
		t.Fatal(err)
	}
	if got := OrderedIEs(m); !slices.Equal(got, []*ie.IE{m.CreatePDR[0], m.OtherIEs[0], m.CreatePDR[1]}) {
		t.Fatal(got)
	}
	m.CreatePDR = []*ie.IE{b, nil, a, b}
	m.OtherIEs = []*ie.IE{nil, extra, extra}
	want := []*ie.IE{b, extra, a, b, extra}
	if got := OrderedIEs(m); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	encoded, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	expected, err := NewGeneric(m.Type, 0, 1, want...).Marshal()
	if err != nil || !bytes.Equal(encoded, expected) {
		t.Fatal(encoded, err)
	}
}

func TestMessageEncodeLocation(t *testing.T) {
	m := NewHeartbeatRequest(1, ie.NewNetworkInstance("x"), ie.NewFQDNIE(ie.NetworkInstance, "bad..name"))
	_, err := m.Marshal()
	var enc *ie.EncodeError
	if !errors.As(err, &enc) || !enc.HasLocation || enc.Offset != 13 || enc.Occurrence != 1 {
		t.Fatal(err)
	}
}
