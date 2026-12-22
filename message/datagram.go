// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package message

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// DatagramError identifies a failed frame in a UDP payload.
// ParseDatagram returns these in DatagramErrors so each failed Request can be
// answered and each failed Response reported (TS 29.244 V20.2.0 clauses 6.5,
// 7.6.7 and 7.6.8).
// Index is zero-based; Offset counts octets from the start of the datagram.
// Header is nil on a frame-count limit or when the input ended before the frame's complete header
// (TS 29.244 V20.2.0 clause 7.6.3: silently discard it). For an unsupported
// version it holds the readable prefix; see UnsupportedVersionError.
type DatagramError struct {
	// Index is the zero-based frame index.
	Index int
	// Offset is the frame start in octets from the datagram start.
	Offset int
	// Header is the received header or unsupported-version prefix; nil for a
	// frame-count limit or incomplete header.
	Header *Header
	// Err is the underlying decoding or framing failure.
	Err error
}

// Error describes the frame position and its failure.
func (e *DatagramError) Error() string {
	if e == nil {
		return "PFCP frame error"
	}
	return fmt.Sprintf("PFCP frame %d at octet %d: %v", e.Index, e.Offset, e.Err)
}

// Unwrap exposes the underlying framing, version or IE decoding failure.
func (e *DatagramError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// DatagramErrors lists the failed frames of one datagram in wire order.
// ParseDatagram returns it when at least one frame failed. Use errors.As to
// obtain it and range over it to answer or report each failed frame.
type DatagramErrors []*DatagramError

// Error describes the first failure and counts the remaining failed frames.
func (e DatagramErrors) Error() string {
	switch len(e) {
	case 0:
		return "no failed PFCP frames"
	case 1:
		return e[0].Error()
	case 2:
		return e[0].Error() + " (and 1 more failed frame)"
	default:
		return fmt.Sprintf("%s (and %d more failed frames)", e[0].Error(), len(e)-1)
	}
}

// Unwrap exposes every non-nil frame error in wire order.
func (e DatagramErrors) Unwrap() []error {
	if len(e) == 0 {
		return nil
	}
	failures := make([]error, 0, len(e))
	for _, failure := range e {
		if failure != nil {
			failures = append(failures, failure)
		}
	}
	return failures
}

// ParseDatagram decodes messages in one UDP payload, borrowing b. Keep b unchanged
// while using the results. It returns every successfully decoded message and a
// DatagramErrors containing one *DatagramError per failed frame, in wire order.
// With no failures the error is nil. The detail count is at most len(b)/16 + 1:
// every frame before a final failure consumes at least a 16-octet session
// header. A terminal failure may instead be an incomplete or missing header,
// or an unbundled node message shorter than 16 octets.
// Error text describes only the first failure and counts the others.
// A malformed body does not prevent decoding later frames. A framing failure
// (incomplete header, inconsistent length, invalid bundle framing) or an
// unsupported version whose layout is unknown stops further decoding.
// A frame with FO=0 that does not end the datagram has an inconsistent length:
// it is reported as InvalidLengthError and neither decoded nor returned.
// A frame with FO=1 that ends the datagram is decoded, and the frame it
// announces is reported missing at the datagram end with a nil Header.
// Applications must process both the returned messages and the error.
// TS 29.244 V20.2.0 clauses 6.5, 7.2.1A, 7.2.2.4.1 and 7.6.2–7.6.7.
func ParseDatagram(b []byte) ([]Message, error) {
	return ParseOptions{}.ParseDatagram(b)
}

// ParseDatagram borrows b unless IE.CopyInput is set. Budget exhaustion
// stops the datagram and returns the successful prefix and indexed failures.
func (o ParseOptions) ParseDatagram(b []byte) ([]Message, error) {
	d, err := o.decoder()
	if err != nil {
		return nil, err
	}
	if o.IE.CopyInput {
		b = bytes.Clone(b)
	}
	var messages []Message
	var failures DatagramErrors
	index, offset := 0, 0
	fail := func(h *Header, err error) {
		failures = append(failures, &DatagramError{Index: index, Offset: offset, Header: h, Err: err})
	}
	for {
		if o.MaxFrames > 0 && index >= o.MaxFrames {
			fail(nil, &ie.LimitError{Resource: "frame count", Limit: o.MaxFrames})
			break
		}
		n, err := frameSize(b)
		if err != nil {
			var v *UnsupportedVersionError
			var l *InvalidLengthError
			var h *Header
			if errors.As(err, &v) {
				h = v.Header
			} else if errors.As(err, &l) {
				h = l.Header
			}
			fail(h, err)
			break
		}
		frame := b[:n:n]
		h := decodeHeaderFields(frame)
		h.Payload = frame[h.headerLen():n:n]
		if (h.HasFO() || index > 0) && !h.HasSEID() {
			fail(&h, ErrInvalidHeader)
			break
		}
		if !h.HasFO() && n != len(b) {
			h.Payload = nil
			err := &InvalidLengthError{Header: &h, Length: n - 4, Received: len(b) - 4}
			fail(err.Header, err)
			break
		}
		// Clause 6.5: handle each framed message as if sent on its own.
		m := newMessage(h.Type)
		if err := unmarshalFrame(m, &h, 0, o.StrictGrouped, &d); err != nil {
			fail(&h, err)
			if errors.Is(err, ie.ErrLimitExceeded) {
				break
			}
		} else {
			messages = append(messages, m)
		}
		if !h.HasFO() {
			break
		}
		b = b[n:]
		offset += n
		index++
	}
	if len(failures) != 0 {
		return messages, failures
	}
	return messages, nil
}

// MarshalDatagram encodes one or more messages for one peer into a UDP payload.
// It sets FO in the output, without changing the inputs' FO flags. Bundling
// requires session messages and prior peer support negotiation; callers must
// ensure all messages target the same peer. Transport size and IP fragmentation
// policy are the caller's responsibility.
// TS 29.244 V20.2.0 clauses 6.5 and 7.2.1A.
func MarshalDatagram(messages ...Message) ([]byte, error) {
	total, external, err := datagramSize(messages)
	if err != nil {
		return nil, err
	}
	dst := make([]byte, total)
	if err := writeDatagram(dst, messages, external); err != nil {
		return nil, err
	}
	return dst, nil
}

// TS 29.244 V20.2.0 clause 7.2.2.4.1 excludes the first four octets.
const maxFrameSize = 4 + 0xffff

func datagramSize(messages []Message) (int, bool, error) {
	if len(messages) == 0 {
		return 0, false, ErrInvalidLength
	}
	total := 0
	external := false
	for _, m := range messages {
		if m == nil {
			return 0, false, ErrNilMessage
		}
		var size int
		if enc := builtInEncoder(m); enc != nil {
			var err error
			size, err = enc.checkedSize()
			if err != nil {
				return 0, false, err
			}
		} else {
			external = true
			size = m.MarshalLen()
			if size < 8 {
				return 0, false, ErrNilMessage
			}
		}
		if size > maxFrameSize || size > math.MaxInt-total {
			return 0, false, ErrInvalidLength
		}
		total += size
	}
	return total, external, nil
}

// MarshalDatagramTo writes one UDP payload into dst without changing the
// input messages. Use disjoint storage and discard dst on encoding errors.
// Only session messages can be bundled (TS 29.244 V20.2.0 clauses 6.5 and 7.2.1A).
func MarshalDatagramTo(dst []byte, messages ...Message) (int, error) {
	total, external, err := datagramSize(messages)
	if err != nil {
		return 0, err
	}
	if len(dst) < total {
		return 0, io.ErrShortBuffer
	}
	if err := writeDatagram(dst[:total:total], messages, external); err != nil {
		return 0, err
	}
	return total, nil
}

// The total bounds the entire write. Built-in encoders backfill each frame's
// length and return its extent, so even long bundles need no size slice.
// An external callback could change a later message. In mixed bundles check
// the size and validation of each subsequent frame again before writing it.
func writeDatagram(dst []byte, messages []Message, external bool) error {
	for k, m := range messages {
		if m == nil {
			return ErrNilMessage
		}
		enc := builtInEncoder(m)
		var size int
		if enc != nil {
			if external {
				n, err := enc.checkedSize()
				if err != nil {
					return err
				}
				if n > len(dst) {
					return ErrInvalidLength
				}
			}
			size = enc.writeFrame(dst)
		} else {
			size = m.MarshalLen()
			if size < 8 || size > maxFrameSize || size > len(dst) {
				return ErrInvalidLength
			}
			frame := dst[:size:size]
			if err := m.MarshalTo(frame); err != nil {
				return err
			}
			// Even an external type embedding a generated message may override
			// MarshalTo. Validate the bytes it actually returned.
			h := Header{Flags: frame[0], Type: frame[1]}
			if h.Version() != 1 {
				return &UnsupportedVersionError{Header: &Header{Flags: h.Flags, Type: h.Type}}
			}
			if err := h.validateFrameFields(size, true); err != nil {
				return err
			}
			if int(binary.BigEndian.Uint16(frame[2:4])) != size-4 {
				return ErrInvalidLength
			}
		}
		if len(messages) > 1 && dst[0]&1 == 0 {
			return ErrInvalidHeader
		}
		dst[0] &^= 4
		if k < len(messages)-1 {
			dst[0] |= 4
		}
		dst = dst[size:]
	}
	if len(dst) != 0 {
		return ErrInvalidLength
	}
	return nil
}
