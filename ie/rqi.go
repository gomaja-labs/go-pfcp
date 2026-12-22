// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewRQI creates a new RQI IE.
// TS 29.244 V20.2.0 clause 8.2.88.
func NewRQI(rqi uint8) *IE {
	if rqi > 1 {
		return newInvalidIE(RQI, ErrInvalidValue)
	}
	return newUint8ValIE(RQI, rqi)
}

// RQI returns RQI in uint8 if the type of IE matches.
func (i *IE) RQI() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case RQI:
		return i.valueAsUint8Masked(0x01)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasRQI reports whether an IE has RQI bit.
func (i *IE) HasRQI() bool {
	if i == nil {
		return false
	}

	v, err := i.RQI()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
