// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewRequestedAccessAvailabilityInformation creates a new RequestedAccessAvailabilityInformation IE.
// TS 29.244 V20.2.0 clause 8.2.152.
func NewRequestedAccessAvailabilityInformation(rrca bool) *IE {
	if !rrca {
		return newInvalidIE(RequestedAccessAvailabilityInformation, ErrInvalidValue)
	}
	return newUint8ValIE(RequestedAccessAvailabilityInformation, flagBit(rrca, 1))
}

// RequestedAccessAvailabilityInformation returns RequestedAccessAvailabilityInformation in uint8 if the type of IE matches.
func (i *IE) RequestedAccessAvailabilityInformation() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case RequestedAccessAvailabilityInformation:
		return i.valueAsUint8Masked(0x01)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasRRCA reports whether an IE has RRCA bit.
func (i *IE) HasRRCA() bool {
	if i == nil {
		return false
	}

	v, err := i.RequestedAccessAvailabilityInformation()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
