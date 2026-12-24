// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package message

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/gomaja-labs/go-pfcp/ie"
	"github.com/gomaja-labs/go-pfcp/internal/wire"
)

// Encoding a built-in message validates and sizes each IE tree once.
// writeFrame emits those same trees, deriving nested lengths as it goes.
// Neither phase caches state on a message or an IE.
type frameEncoder interface {
	Message
	checkedSize() (int, error)
	writeFrame([]byte) int
}

func marshalMessage(m frameEncoder) ([]byte, error) {
	n, err := m.checkedSize()
	if err != nil {
		return nil, err
	}
	b := make([]byte, n)
	m.writeFrame(b)
	return b, nil
}

func marshalMessageTo(m frameEncoder, b []byte) error {
	n, err := m.checkedSize()
	if err != nil {
		return err
	}
	if len(b) < n {
		return io.ErrShortBuffer
	}
	m.writeFrame(b[:n:n])
	return nil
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
	o.consume(ies...)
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
	// Link occurrences by position in reverse order. A one-based index
	// lets a missing map entry terminate the list. Repeated pointers are
	// distinct occurrences (TS 29.244 §7.2.3.4).
	head := make(map[ie.IEType]int)
	var small [32]int
	next := small[:]
	if len(ies) > len(next) {
		next = make([]int, len(ies))
	}
	for k := len(ies) - 1; k >= 0; k-- {
		if i := ies[k]; i != nil {
			next[k] = head[i.Type]
			head[i.Type] = k + 1
		}
	}
	result := make([]*ie.IE, 0, len(ies))
	for b := h.Payload; len(b) >= 4; {
		typ := ie.IEType(binary.BigEndian.Uint16(b[:2]))
		n := 4 + int(binary.BigEndian.Uint16(b[2:4]))
		if n > len(b) {
			break
		}
		if k := head[typ]; k != 0 {
			result = append(result, ies[k-1])
			head[typ] = next[k-1]
			next[k-1] = -1
		}
		b = b[n:]
	}
	for k, i := range ies {
		if i != nil && next[k] != -1 {
			result = append(result, i)
		}
	}
	return result
}

// A zero expected type denotes OtherIEs, which has no type restriction
// (TS 29.244 V20.2.0 §§7.6.9–7.6.10).
type frameSizeCounter int

func (n *frameSizeCounter) add(expected ie.IEType, ies ...*ie.IE) error {
	for _, i := range ies {
		if i == nil {
			continue
		}
		if expected != 0 && i.Type != expected {
			return &ie.InvalidTypeError{Type: i.Type}
		}
		size, err := i.CheckedMarshalLen()
		if err != nil {
			return err
		}
		*n += frameSizeCounter(size)
		if *n > maxFrameSize {
			return ErrInvalidLength
		}
	}
	return nil
}

// Only failures need a combined slice. Report the first bad IE in wire
// order, which can differ from field order on edited or received messages.
func locateEncodeError(m Message, start int, err error) error {
	var enc *ie.EncodeError
	if !errors.As(err, &enc) {
		return err
	}
	ies := OrderedIEs(m)
	for k, i := range ies {
		n, e := i.CheckedMarshalLen()
		if e != nil {
			if errors.As(e, &enc) {
				enc.Offset += start
				if len(enc.Path) == 0 {
					for _, prev := range ies[:k] {
						if prev.Type == i.Type {
							enc.Occurrence++
						}
					}
				}
			}
			return e
		}
		start += n
	}
	return err
}

type messageEncoder struct {
	dst    []byte
	offset int
}

func writeIE(i *ie.IE, b []byte) int {
	return wire.WriteIE(b, uint16(i.Type), i.EnterpriseID, i.Payload, i.ChildIEs, writeIE)
}

func (e *messageEncoder) write(ies ...*ie.IE) {
	for _, i := range ies {
		if i != nil {
			e.offset += writeIE(i, e.dst[e.offset:])
		}
	}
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

func (o *wireOrder) consume(ies ...*ie.IE) {
	for _, i := range ies {
		if *o == nil {
			return
		}
		if i != nil {
			o.take(i.Type)
		}
	}
}
