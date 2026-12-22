// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import "encoding/binary"

// NewMultiplier creates a new Multiplier IE.
// TS 29.244 V20.2.0 clause 8.2.84 and RFC 8506 §§8.9–8.10.
func NewMultiplier(val int64, exp int32) *IE {
	i := New(Multiplier, make([]byte, 12))
	binary.BigEndian.PutUint64(i.Payload[0:8], uint64(val))
	binary.BigEndian.PutUint32(i.Payload[8:12], uint32(exp))

	return i
}

// Multiplier returns Multiplier in []byte if the type of IE matches.
func (i *IE) Multiplier() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case Multiplier:
		if err := i.validateFixedValue(); err != nil {
			return nil, err
		}
		return i.Payload, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// ValueDigits returns ValueDigits in int64 if the type of IE matches.
func (i *IE) ValueDigits() (int64, error) {
	b, err := i.Multiplier()
	if err != nil {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(b[:8])), nil
}

// Exponent returns Exponent in int32 if the type of IE matches.
func (i *IE) Exponent() (int32, error) {
	b, err := i.Multiplier()
	if err != nil {
		return 0, err
	}
	return int32(binary.BigEndian.Uint32(b[8:12])), nil
}
