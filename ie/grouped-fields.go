package ie

import (
	"errors"
	"io"
)

func groupedChildren(i *IE) ([]*IE, error) {
	if i.ChildIEs != nil {
		return i.ValueAsGrouped()
	}
	return parseGroupedFields(i.Type, i.Payload, false)
}

// TS 29.244 V20.2.0 clauses 8.1.1 and 8.1.2 allow an empty grouped value.
func parseGroupedFields(t IEType, b []byte, own bool) ([]*IE, error) {
	if len(b) > 65535 {
		return nil, &DecodeError{Type: t, Err: ErrInvalidLength}
	}
	return DecodeOptions{CopyInput: own}.ValueAsGrouped(&IE{Type: t, Payload: b})
}

// groupEncoder checks every child before writing. The first path slot
// accounts for the implicit enclosing group in a Fields value.
type groupEncoder struct {
	typ    IEType
	offset int
	dst    []byte
}

func (e *groupEncoder) add(children ...*IE) error {
	for k, c := range children {
		if c == nil {
			continue
		}
		if e.dst != nil {
			e.offset += c.writeIE(e.dst[e.offset:])
			continue
		}
		n, err := c.sizeAt(make([]*IE, 1, maxGroupedDepth))
		if err != nil {
			return childError(e.typ, children[:k], e.offset, err)
		}
		e.offset += n
		if e.offset > 65535 {
			return &EncodeError{Type: e.typ, Err: ErrInvalidLength}
		}
	}
	return nil
}

func (e *groupEncoder) destination(b []byte) error {
	if len(b) < e.offset {
		return io.ErrShortBuffer
	}
	e.offset = 0
	e.dst = b
	return nil
}

// An extra occurrence may follow a named field of the same type.
// Only collect the table fields for this count when encoding failed.
func extraChildError(err error, children []*IE, extras int) error {
	var e *EncodeError
	if errors.As(err, &e) && len(e.Path) == 1 {
		e.Occurrence += occurrence(children[:len(children)-extras], e.Type)
	}
	return err
}

// validateField checks named children against the defining content table.
// OtherIEs has no type restriction (TS 29.244 V20.2.0 clauses 7.6.9 and 7.6.10).
func validateField(expected IEType, children ...*IE) error {
	for _, child := range children {
		if child != nil && child.Type != expected {
			return &InvalidTypeError{Type: child.Type}
		}
	}
	return nil
}
