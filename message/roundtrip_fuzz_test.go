package message_test

import (
	"bytes"
	"errors"
	"io"
	"sync"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
	"github.com/gomaja-labs/go-pfcp/message"
)

// TS 29.244 §§7.2.2, 7.3 and 8.1.1. Use a valid enterprise IE to vary
// message length independently of each message's procedural requirements.
func FuzzMessageRoundTrip(f *testing.F) {
	for k := range allMessages() {
		f.Add(byte(k), uint32(0xffffff), uint64(42), byte(15), []byte{1, 2, 3})
	}
	f.Fuzz(func(t *testing.T, index byte, sequence uint32, endpoint uint64, priority byte, value []byte) {
		types := allMessages()
		dst := types[int(index)%len(types)]
		typ := dst.MessageType()
		src := message.NewGeneric(typ, endpoint, sequence&0xffffff)
		if typ != message.MsgTypeVersionNotSupportedResponse {
			src.AddIE(ie.NewVendorSpecificIE(0x8001, 42, value[:min(len(value), 1024)]))
		}
		if src.HasSEID() && priority&16 == 0 {
			if err := src.SetMP(priority & 15); err != nil {
				t.Fatal(err)
			}
		}
		wire, err := src.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := message.Parse(wire)
		if err != nil || decoded.MessageType() != typ || decoded.Sequence() != src.Sequence() || decoded.SEID() != src.SEID() {
			t.Fatal("header changed", err)
		}
		input := bytes.Clone(wire)
		if err := dst.UnmarshalBinary(input); err != nil {
			t.Fatal(err)
		}
		clear(input)
		for _, m := range []message.Message{decoded, dst} {
			got, err := m.(interface{ Marshal() ([]byte, error) }).Marshal()
			if err != nil || m.MarshalLen() != len(wire) || !bytes.Equal(got, wire) {
				t.Fatalf("%T round trip: %v", m, err)
			}
			buf := bytes.Repeat([]byte{0xa5}, len(wire)+1)
			if err := m.MarshalTo(buf[:len(wire)-1]); !errors.Is(err, io.ErrShortBuffer) {
				t.Fatalf("%T short buffer: %v", m, err)
			}
			if err := m.MarshalTo(buf); err != nil || !bytes.Equal(buf[:len(wire)], wire) || buf[len(wire)] != 0xa5 {
				t.Fatalf("%T MarshalTo: %v", m, err)
			}
		}
	})
}

// TS 29.244 §§6.5, 7.2.1A and 7.2.3.4. Exercise repeated occurrences,
// reordered groups and the same IE pointer in multiple positions.
func TestConcurrentEditedBundle(t *testing.T) {
	var items []*ie.IE
	for id := range 33 {
		items = append(items, ie.NewUpdatePDR(ie.NewPDRID(uint16(id))), ie.NewUpdateFAR(ie.NewFARID(uint32(id))))
	}
	wire, err := message.NewGeneric(message.MsgTypeSessionModificationRequest, 42, 1, items...).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	m, err := message.ParseSessionModificationRequest(wire)
	if err != nil {
		t.Fatal(err)
	}
	m.UpdatePDR[1] = m.UpdatePDR[0]
	items[2] = items[0]
	m.UpdateFAR = append(m.UpdateFAR, nil, m.UpdateFAR[0])
	items = append(items, items[1])
	ref := message.NewGeneric(message.MsgTypeSessionModificationRequest, 42, 1, items...)
	want, err := message.MarshalDatagram(ref, ref)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			out := make([]byte, len(want))
			for range 32 {
				n, err := message.MarshalDatagramTo(out, m, m)
				if err != nil || n != len(want) || !bytes.Equal(out, want) {
					t.Errorf("edited order: %v", err)
					return
				}
				frames, err := message.ParseDatagram(out)
				if err != nil || len(frames) != 2 {
					t.Errorf("bundle: %v", err)
					return
				}
				again, err := message.MarshalDatagram(frames...)
				if err != nil || !bytes.Equal(again, want) {
					t.Errorf("bundle replay: %v", err)
					return
				}
			}
		})
	}
	wg.Wait()
}
