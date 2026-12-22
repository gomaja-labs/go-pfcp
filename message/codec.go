// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package message

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/gomaja-labs/go-pfcp/ie"
)

type messageFields interface {
	MarshalTo([]byte) error
	MarshalLen() int
}

func marshalMessage(m messageFields) ([]byte, error) {
	n := m.MarshalLen()
	if n == 0 {
		return nil, ErrNilMessage
	}
	if n-4 > 0xffff {
		return nil, ErrInvalidLength
	}
	b := make([]byte, n)
	if err := m.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// OrderedIEs returns a new slice of the current non-nil IE pointers in
// encoding order. Editing an IE changes the message. Nil, header-only and
// external messages without a field traversal return nil.
func OrderedIEs(m Message) []*ie.IE {
	v, ok := m.(interface {
		messageHeader() *Header
		messageIEs() []*ie.IE
	})
	if !ok || v.messageHeader() == nil {
		return nil
	}
	ies := v.messageIEs()
	if len(ies) == 0 {
		return nil
	}
	return orderedIEs(v.messageHeader(), ies)
}

// wireOrder tracks the unconsumed TLVs of a received ordering template.
// Nil means no template or a mismatch. A non-nil empty suffix is an exact
// match only after the last current IE has been checked.
type wireOrder []byte

func (o *wireOrder) take(t ie.IEType) {
	b := *o
	if len(b) < 4 || ie.IEType(binary.BigEndian.Uint16(b)) != t {
		*o = nil
		return
	}
	n := 4 + int(binary.BigEndian.Uint16(b[2:4]))
	if n > len(b) {
		*o = nil
		return
	}
	*o = b[n:]
}

func (o wireOrder) matches(ies []*ie.IE) bool {
	for _, i := range ies {
		if o == nil {
			return false
		}
		if i != nil {
			o.take(i.Type)
		}
	}
	return o != nil && len(o) == 0
}

// orderedIEs uses the received top-level type order as a template. Within a
// type, occurrences follow their current field/list order. Excess occurrences
// append in constructor order. Payload supplies only the type-order template;
// all values are encoded from the current exported IE fields.
// TS 29.244 V20.2.0 clauses 7.2.1 and 7.2.3.4.
func orderedIEs(h *Header, ies []*ie.IE) []*ie.IE {
	if len(h.Payload) == 0 || wireOrder(h.Payload).matches(ies) {
		return ies
	}
	return mergeIEs(h, ies)
}

func mergeIEs(h *Header, ies []*ie.IE) []*ie.IE {
	queues := make(map[ie.IEType][]*ie.IE)
	for _, i := range ies {
		if i != nil {
			queues[i.Type] = append(queues[i.Type], i)
		}
	}
	result := make([]*ie.IE, 0, len(ies))
	used := make(map[*ie.IE]int)
	for b := h.Payload; len(b) >= 4; {
		typ := ie.IEType(binary.BigEndian.Uint16(b[:2]))
		n := 4 + int(binary.BigEndian.Uint16(b[2:4]))
		if n > len(b) {
			break
		}
		if q := queues[typ]; len(q) > 0 {
			result = append(result, q[0])
			used[q[0]]++
			queues[typ] = q[1:]
		}
		b = b[n:]
	}
	for _, i := range ies {
		if i == nil {
			continue
		}
		if used[i] > 0 {
			used[i]--
			continue
		}
		result = append(result, i)
	}
	return result
}

type messageEncoder struct {
	dst    []byte
	offset int
	start  int
}

func marshalMessageTo(h *Header, expected uint8, n int, b []byte) (messageEncoder, error) {
	if h == nil {
		return messageEncoder{}, ErrNilMessage
	}
	if h.Type != expected {
		return messageEncoder{}, ErrInvalidHeader
	}
	// TS 29.244 V20.2.0 clause 7.4.4.7 also applies to Generic.
	if expected == MsgTypeVersionNotSupportedResponse && (len(h.Payload) != 0 || n != 8) {
		return messageEncoder{}, ErrInvalidLength
	}
	if err := h.validateFrame(n, false); err != nil {
		return messageEncoder{}, err
	}
	if len(b) < n {
		return messageEncoder{}, io.ErrShortBuffer
	}
	start := h.headerLen()
	h.writeHeader(b[:start], n)
	return messageEncoder{dst: b[:n:n], offset: start, start: start}, nil
}

func (e *messageEncoder) write(ies ...*ie.IE) error {
	for _, i := range ies {
		if i == nil {
			continue
		}
		if err := i.MarshalTo(e.dst[e.offset:]); err != nil {
			var enc *ie.EncodeError
			if errors.As(err, &enc) {
				enc.Offset += e.offset
				enc.HasLocation = true
				if len(enc.Path) == 0 {
					for b := e.dst[e.start:e.offset]; len(b) > 0; {
						if ie.IEType(binary.BigEndian.Uint16(b)) == i.Type {
							enc.Occurrence++
						}
						b = b[4+int(binary.BigEndian.Uint16(b[2:4])):]
					}
				}
			}
			return err
		}
		e.offset += 4 + int(binary.BigEndian.Uint16(e.dst[e.offset+2:]))
	}
	return nil
}

func appendIEs(dst []*ie.IE, ies ...*ie.IE) []*ie.IE {
	for _, i := range ies {
		if i != nil {
			dst = append(dst, i)
		}
	}
	return dst
}

// assignIE retains additional occurrences without changing the public field
// layout. The first occurrence occupies the named field, the rest remain in OtherIEs.
// TS 29.244 V20.2.0 clause 7.6.10.
func assignIE(dst **ie.IE, value *ie.IE, extras *[]*ie.IE) {
	if *dst == nil {
		*dst = value
	} else {
		*extras = append(*extras, value)
	}
}

// validateField checks named children against the defining content table.
// OtherIEs has no type restriction (TS 29.244 V20.2.0 clauses 7.6.9 and 7.6.10).
// Consume matching TLVs here so an unchanged message needs no combined slice.
func (o *wireOrder) validateField(expected ie.IEType, children ...*ie.IE) error {
	for _, child := range children {
		if child == nil {
			continue
		}
		if child.Type != expected {
			return &ie.InvalidTypeError{Type: child.Type}
		}
		if *o != nil {
			o.take(expected)
		}
	}
	return nil
}
