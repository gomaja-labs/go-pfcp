// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package message_test

import (
	"errors"
	"io"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
	"github.com/gomaja-labs/go-pfcp/message"

	"github.com/gomaja-labs/go-pfcp/internal/testutil"
)

func TestVersionNotSupportedResponse(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Description: "Normal",
			Structured:  message.NewVersionNotSupportedResponse(seq),
			Serialized: []byte{
				0x20, 0x0b, 0x00, 0x04, 0x11, 0x22, 0x33, 0x00,
			},
		},
	}

	testutil.Run(t, cases, func(b []byte) (testutil.Serializable, error) {
		v, err := message.ParseVersionNotSupportedResponse(b)
		if err != nil {
			return nil, err
		}
		v.Payload = nil
		return v, nil
	})
}

// TS 29.244 V20.2.0 clause 7.4.4.7 permits only the eight-octet node header.
func TestVersionNotSupportedHeaderOnly(t *testing.T) {
	m := message.NewVersionNotSupportedResponse(1)
	for _, body := range [][]byte{{1}, {0, 19, 0, 1, 1}} {
		m.Header.Payload = body
		if m.MarshalLen() != 8 {
			t.Fatal("payload affected size")
		}
		checkHeaderOnlyEncoding(t, m.Header)
		checkHeaderOnlyEncoding(t, m)
		checkHeaderOnlyEncoding(t, &message.Generic{Header: m.Header})
		wire := append([]byte{0x20, 11, 0, byte(4 + len(body)), 0, 0, 1, 0}, body...)
		m.Header.Payload = nil
		m.SetSequenceNumber(2)
		if err := m.UnmarshalBinary(wire); !errors.Is(err, message.ErrInvalidLength) || m.Sequence() != 2 {
			t.Fatal("receiver changed or body accepted", err)
		}
		if _, err := message.ParseVersionNotSupportedResponse(wire); !errors.Is(err, message.ErrInvalidLength) {
			t.Fatal(err)
		}
		if _, err := message.ParseGeneric(wire); !errors.Is(err, message.ErrInvalidLength) {
			t.Fatal(err)
		}
		if _, err := message.Parse(wire); !errors.Is(err, message.ErrInvalidLength) {
			t.Fatal(err)
		}
		if msgs, err := message.ParseDatagram(wire); !errors.Is(err, message.ErrInvalidLength) || len(msgs) != 0 {
			t.Fatal(msgs, err)
		}
	}
	generic := message.NewGeneric(message.MsgTypeVersionNotSupportedResponse, 0, 1, ie.NewCause(1))
	checkHeaderOnlyEncoding(t, generic)
	for _, flag := range []uint8{1, 2, 4} {
		m.Header.Flags = 0x20 | flag
		if _, err := m.Marshal(); !errors.Is(err, message.ErrInvalidHeader) {
			t.Errorf("flag %d: %v", flag, err)
		}
	}
	m.Header.Flags = 0x20
	if err := m.MarshalTo(make([]byte, 7)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatal(err)
	}
	m.Header = nil
	if m.MarshalLen() != 0 || !errors.Is(m.MarshalTo(nil), message.ErrNilMessage) {
		t.Fatal("nil header")
	}
}

func checkHeaderOnlyEncoding(t *testing.T, v interface {
	Marshal() ([]byte, error)
	MarshalTo([]byte) error
}) {
	t.Helper()
	dst := make([]byte, 32)
	if b, err := v.Marshal(); b != nil || !errors.Is(err, message.ErrInvalidLength) {
		t.Fatalf("%T.Marshal: %x, %v", v, b, err)
	}
	if err := v.MarshalTo(dst); !errors.Is(err, message.ErrInvalidLength) {
		t.Fatalf("%T.MarshalTo: %v", v, err)
	}
	if m, ok := v.(message.Message); ok {
		if b, err := message.MarshalDatagram(m); b != nil || !errors.Is(err, message.ErrInvalidLength) {
			t.Fatalf("MarshalDatagram(%T): %x, %v", m, b, err)
		}
		if n, err := message.MarshalDatagramTo(dst, m); n != 0 || !errors.Is(err, message.ErrInvalidLength) {
			t.Fatalf("MarshalDatagramTo(%T): %d, %v", m, n, err)
		}
	}
}
