// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewMPTCPControlInformation creates a new MPTCPControlInformation IE.
// TS 29.244 V20.2.0 clause 8.2.154.
func NewMPTCPControlInformation(tci bool) *IE {
	return newUint8ValIE(MPTCPControlInformation, flagBit(tci, 1))
}

// MPTCPControlInformation returns MPTCPControlInformation in uint8 if the type of IE matches.
func (i *IE) MPTCPControlInformation() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case MPTCPControlInformation:
		return i.valueAsUint8Masked(0x01)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasTCI reports whether an IE has TCI bit.
func (i *IE) HasTCI() bool {
	if i == nil {
		return false
	}

	v, err := i.MPTCPControlInformation()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
