package wire

import "encoding/binary"

// WriteIE emits an already validated IE. The caller must have checked the
// complete tree and the destination size without intervening mutations.
// Fill Length on return so groups require no additional sizing walks.
// TS 29.244 V20.2.0 §8.1.1 includes Enterprise ID in Length.
func WriteIE[T any](b []byte, typ, enterprise uint16, payload []byte, children []*T, write func(*T, []byte) int) int {
	offset := 4
	if typ&0x8000 != 0 {
		offset += 2
	}
	if children == nil {
		// Move the payload before the header can overwrite its source.
		offset += copy(b[offset:], payload)
	} else {
		for _, child := range children {
			if child != nil {
				offset += write(child, b[offset:])
			}
		}
	}
	binary.BigEndian.PutUint16(b, typ)
	if typ&0x8000 != 0 {
		binary.BigEndian.PutUint16(b[4:], enterprise)
	}
	binary.BigEndian.PutUint16(b[2:4], uint16(offset-4))
	return offset
}
