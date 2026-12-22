// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewIPVersion creates a new IPVersion IE.
// TS 29.244 V20.2.0 clause 8.2.177.
func NewIPVersion(v4, v6 bool) *IE {
	if !v4 && !v6 {
		return newInvalidIE(IPVersion, ErrInvalidValue)
	}
	return newUint8ValIE(IPVersion, flagBit(v4, 1)|flagBit(v6, 2))
}

// IPVersion returns IPVersion in uint8 if the type of IE matches.
func (i *IE) IPVersion() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case IPVersion:
		return i.valueAsUint8Masked(0x03)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}
