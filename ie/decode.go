package ie

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"slices"
)

// DecodeOptions controls one decode operation. Negative limits return ErrInvalidValue.
type DecodeOptions struct {
	// MaxGroupedDepth limits enclosing groups, including the group being opened.
	// Zero selects 16. Encoding always enforces the default depth.
	MaxGroupedDepth int
	// MaxIEs counts all IE headers, including children and attempts in malformed
	// groups. Zero relies on the four octets consumed by each IE header.
	MaxIEs int
	// CopyInput copies the input once. Otherwise the result borrows the input.
	CopyInput bool
}

// Decoder shares an IE count across successive sequences, such as the bodies
// of one datagram. Its zero value uses default options. Use it serially.
type Decoder struct {
	opts  DecodeOptions
	count int
}

// NewDecoder validates the options and starts a fresh decode budget.
func (o DecodeOptions) NewDecoder() (Decoder, error) {
	if o.MaxGroupedDepth < 0 || o.MaxIEs < 0 {
		return Decoder{}, ErrInvalidValue
	}
	return Decoder{opts: o}, nil
}

func (d *Decoder) input(b []byte) []byte {
	if d.opts.CopyInput {
		return bytes.Clone(b)
	}
	return b
}

func (d *Decoder) charge(t IEType, grouped bool, path []IEType) error {
	if max := d.opts.MaxIEs; max > 0 {
		if d.count >= max {
			return &LimitError{Resource: "IE count", Limit: max, Type: t, Path: slices.Clone(path)}
		}
		d.count++
	}
	if grouped {
		depth := d.opts.MaxGroupedDepth
		if depth == 0 {
			depth = maxGroupedDepth
		}
		if len(path) >= depth {
			return &LimitError{Resource: "grouped depth", Limit: depth, Type: t, Path: slices.Clone(path)}
		}
	}
	return nil
}

// Parse decodes exactly one IE, borrowing b until the result is discarded.
func Parse(b []byte) (*IE, error) { return DecodeOptions{}.Parse(b) }

// Parse decodes exactly one IE. It borrows b unless CopyInput is set.
func (o DecodeOptions) Parse(b []byte) (*IE, error) {
	d, err := o.NewDecoder()
	if err != nil {
		return nil, err
	}
	var path [maxGroupedDepth]IEType
	i := &IE{}
	n, err := d.one(i, d.input(b), 0, path[:0], nil, false)
	if err != nil {
		return nil, err
	}
	if n != len(b) {
		return nil, &DecodeError{Type: i.Type, HasLocation: true, Err: ErrInvalidLength}
	}
	return i, nil
}

// ParseMultiIEs strictly decodes a sequence of IEs borrowing b.
func ParseMultiIEs(b []byte) ([]*IE, error) { return DecodeOptions{}.ParseMultiIEs(b) }

// ParseMultiIEs strictly decodes a sequence, borrowing b unless CopyInput is set.
func (o DecodeOptions) ParseMultiIEs(b []byte) ([]*IE, error) {
	d, err := o.NewDecoder()
	if err != nil {
		return nil, err
	}
	return d.ParseMultiIEs(b)
}

// ParseMultiIEs strictly decodes a sequence against the shared budget.
func (d *Decoder) ParseMultiIEs(b []byte) ([]*IE, error) {
	var path [maxGroupedDepth]IEType
	return d.sequence(d.input(b), 0, path[:0], false)
}

// ParseMessageIEs borrows b and preserves malformed grouped values as raw
// payloads. Top-level framing errors and resource limits always fail.
// TS 29.244 V20.2.0 clauses 7.6.7 through 7.6.10.
func ParseMessageIEs(b []byte) ([]*IE, error) { return DecodeOptions{}.ParseMessageIEs(b) }

// ParseMessageIEs preserves malformed groups and borrows b unless CopyInput is set.
func (o DecodeOptions) ParseMessageIEs(b []byte) ([]*IE, error) {
	d, err := o.NewDecoder()
	if err != nil {
		return nil, err
	}
	return d.ParseMessageIEs(b)
}

// ParseMessageIEs decodes a message body against the shared budget.
// Malformed grouped values are retained as opaque payloads.
func (d *Decoder) ParseMessageIEs(b []byte) ([]*IE, error) {
	var path [maxGroupedDepth]IEType
	return d.sequence(d.input(b), 0, path[:0], true)
}

// ValueAsGrouped returns existing children or strictly decodes a raw value.
// The parent counts toward depth. MaxIEs counts children and descendants.
// Raw known groups in existing children count toward both limits and remain raw.
// CopyInput also detaches previously decoded children from their backing bytes.
func (o DecodeOptions) ValueAsGrouped(i *IE) ([]*IE, error) {
	d, err := o.NewDecoder()
	if err != nil {
		return nil, err
	}
	if i == nil {
		return nil, ErrIENotFound
	}
	var path [maxGroupedDepth]IEType
	path[0] = i.Type
	if i.ChildIEs != nil {
		return d.existing(i.ChildIEs, path[:1])
	}
	return d.sequence(d.input(i.Payload), 0, path[:1], false)
}

func nonNilChildren(children []*IE) []*IE {
	if n := slices.Index(children, nil); n >= 0 {
		result := make([]*IE, 0, len(children)-1)
		result = append(result, children[:n]...)
		for _, c := range children[n+1:] {
			if c != nil {
				result = append(result, c)
			}
		}
		return result
	}
	return children
}

func (d *Decoder) existing(children []*IE, path []IEType) ([]*IE, error) {
	var result []*IE
	if d.opts.CopyInput {
		result = make([]*IE, 0, len(children))
	}
	for _, child := range children {
		if child == nil {
			continue
		}
		grouped := child.ChildIEs != nil || child.IsGrouped()
		if err := d.charge(child.Type, grouped, path); err != nil {
			return nil, err
		}
		var nested []*IE
		if child.ChildIEs != nil {
			var err error
			nested, err = d.existing(child.ChildIEs, append(path, child.Type))
			if err != nil {
				return nil, err
			}
		} else if grouped && len(child.Payload) != 0 {
			// Charge the raw descendants without changing the caller's representation.
			if _, err := d.sequence(child.Payload, 0, append(path, child.Type), false); err != nil {
				return nil, err
			}
		}
		if d.opts.CopyInput {
			v := *child
			v.Payload = bytes.Clone(v.Payload)
			v.ChildIEs = nested
			result = append(result, &v)
		}
	}
	if !d.opts.CopyInput {
		return nonNilChildren(children), nil
	}
	return result, nil
}

// Reserve siblings together. Look ahead only within the current sequence,
// never into a group's contents. Cap the batch so retaining one child keeps
// at most 31 other siblings and their referenced data alive. Decoder.one
// charges the budget and reports errors in wire order (TS 29.244 §§7.6.7 and 8.1.1).
func (d *Decoder) batchSize(b []byte) int {
	limit := 32
	if d.opts.MaxIEs > 0 {
		limit = min(limit, d.opts.MaxIEs-d.count)
	}
	n := 1
	for n < limit && len(b) >= 4 {
		size := 4 + int(binary.BigEndian.Uint16(b[2:4]))
		if size >= len(b) {
			break
		}
		b = b[size:]
		n++
	}
	return n
}

func (d *Decoder) sequence(b []byte, base int, path []IEType, tolerant bool) ([]*IE, error) {
	var ies []*IE
	for len(b) > 0 {
		count := d.batchSize(b)
		values := make([]IE, count)
		ies = slices.Grow(ies, count)
		for k := range values {
			i := &values[k]
			n, err := d.one(i, b, base, path, ies, tolerant)
			if err != nil {
				return nil, err
			}
			ies = append(ies, i)
			b = b[n:]
			base += n
		}
	}
	return ies, nil
}

func occurrence(siblings []*IE, t IEType) int {
	n := 0
	for _, s := range siblings {
		if s != nil && s.Type == t {
			n++
		}
	}
	return n
}

var truncatedIE = &safeError{
	msg:   ErrInvalidLength.Error() + ": " + io.ErrUnexpectedEOF.Error(),
	cause: errors.Join(ErrInvalidLength, io.ErrUnexpectedEOF),
}

// TS 29.244 V20.2.0 clause 8.1.1 includes Enterprise ID in Length.
// Advance by the declared length even when a group remains opaque.
func (d *Decoder) one(v *IE, b []byte, base int, path []IEType, prior []*IE, tolerant bool) (int, error) {
	var typ IEType
	if len(b) >= 2 {
		typ = IEType(binary.BigEndian.Uint16(b))
	}
	failure := func(err error) error {
		return &DecodeError{Type: typ, TypeUnknown: len(b) < 2, Path: slices.Clone(path), Offset: base, Occurrence: occurrence(prior, typ), HasLocation: true, Err: err}
	}
	if len(b) < 4 {
		return 0, failure(truncatedIE)
	}
	grouped := isGroupedType(typ)
	if err := d.charge(typ, grouped, path); err != nil {
		return 0, err
	}
	end := 4 + int(binary.BigEndian.Uint16(b[2:4]))
	if end > len(b) {
		return 0, failure(truncatedIE)
	}
	v.Type = typ
	start := 4
	if v.IsVendorSpecific() {
		if end < 6 {
			return 0, failure(ErrInvalidLength)
		}
		v.EnterpriseID = binary.BigEndian.Uint16(b[4:6])
		start = 6
	}
	v.Payload = b[start:end:end]
	if grouped {
		children, err := d.sequence(v.Payload, base+start, append(path, typ), false)
		if err != nil {
			if !tolerant || errors.Is(err, ErrLimitExceeded) {
				return 0, err
			}
			return end, nil
		}
		if children == nil {
			children = []*IE{}
		}
		v.ChildIEs, v.Payload = children, nil
	}
	return end, nil
}
