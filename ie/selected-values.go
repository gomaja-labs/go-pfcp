package ie

import (
	"encoding/binary"
	"io"
	"math/bits"
)

// TS 29.244 V20.2.0 clauses 8.2.13, 8.2.16, 8.2.44, 8.2.50,
// 8.2.86 and 8.2.169 encode selected counters in low-to-high bit order.
type selectedValue interface{ uint32 | uint64 }

func selectedWidth[T selectedValue]() int {
	if _, ok := any(T(0)).(uint32); ok {
		return 4
	}
	return 8
}

func selectedLen[T selectedValue](flags uint8, values ...T) int {
	if flags == 0 || flags>>len(values) != 0 {
		return 0
	}
	for k, v := range values {
		if flags&(1<<k) == 0 && v != 0 {
			return 0
		}
	}
	return 1 + bits.OnesCount8(flags)*selectedWidth[T]()
}

// marshalSelected validates and sizes the selected counters once before allocation.
func marshalSelected[T selectedValue](flags uint8, values ...T) ([]byte, error) {
	n := selectedLen(flags, values...)
	if n == 0 {
		return nil, ErrInvalidValue
	}
	b := make([]byte, n)
	writeSelected(b, flags, values...)
	return b, nil
}

func encodeSelected[T selectedValue](b []byte, flags uint8, values ...T) error {
	n := selectedLen(flags, values...)
	if n == 0 {
		return ErrInvalidValue
	}
	if len(b) < n {
		return io.ErrShortBuffer
	}
	writeSelected(b, flags, values...)
	return nil
}

func writeSelected[T selectedValue](b []byte, flags uint8, values ...T) {
	b[0] = flags
	offset := 1
	for k, v := range values {
		if flags&(1<<k) == 0 {
			continue
		}
		switch x := any(v).(type) {
		case uint64:
			binary.BigEndian.PutUint64(b[offset:], x)
			offset += 8
		case uint32:
			binary.BigEndian.PutUint32(b[offset:], x)
			offset += 4
		}
	}
}

func decodeSelected[T selectedValue](b []byte, values ...*T) (uint8, error) {
	if len(b) == 0 {
		return 0, io.ErrUnexpectedEOF
	}
	flags := b[0] & uint8(1<<len(values)-1)
	if flags == 0 {
		return 0, ErrInvalidValue
	}
	if len(b) < 1+bits.OnesCount8(flags)*selectedWidth[T]() {
		return 0, io.ErrUnexpectedEOF
	}
	offset := 1
	for k, v := range values {
		if flags&(1<<k) == 0 {
			continue
		}
		switch x := any(v).(type) {
		case *uint64:
			*x = binary.BigEndian.Uint64(b[offset:])
			offset += 8
		case *uint32:
			*x = binary.BigEndian.Uint32(b[offset:])
			offset += 4
		}
	}
	return flags, nil
}
