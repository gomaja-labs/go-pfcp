package message_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/gomaja-labs/go-pfcp/message"
)

// TS 29.244 §§7.2.2.2–7.2.2.4.1. A header may be prepended in place.
func TestHeaderMarshalToOverlap(t *testing.T) {
	for _, typ := range []byte{message.MsgTypeHeartbeatRequest, message.MsgTypeSessionReportRequest} {
		payload := []byte{0, 96, 0, 4, 1, 2, 3, 4}
		h := message.NewHeader(typ, 42, 0xffffff, payload)
		want, err := h.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		for off := 0; off <= len(want)-len(payload); off++ {
			dst := bytes.Repeat([]byte{0xaa}, len(want)+1)
			h.Payload = dst[off : off+len(payload)]
			copy(h.Payload, payload)
			before := bytes.Clone(dst)
			if err := h.MarshalTo(dst[:len(want)-1]); !errors.Is(err, io.ErrShortBuffer) || !bytes.Equal(dst, before) {
				t.Fatalf("type %d short buffer changed or wrong error: %v", typ, err)
			}
			if err := h.MarshalTo(dst); err != nil || !bytes.Equal(dst[:len(want)], want) || dst[len(want)] != 0xaa {
				t.Fatalf("type %d offset %d: got %x, want %x, error %v", typ, off, dst, want, err)
			}
		}
	}
}
