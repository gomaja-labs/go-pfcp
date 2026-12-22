// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// AccessType definitions.
const (
	// AccessType3GPP selects 3 GPP.
	AccessType3GPP uint8 = 0
	// AccessTypeNon3GPP selects Non3 GPP.
	AccessTypeNon3GPP uint8 = 1
)

// AvailabilityStatus definitions.
const (
	// AvailabilityStatusAccessHasBecomeUnavaiable selects Access Has Become Unavailable.
	AvailabilityStatusAccessHasBecomeUnavaiable uint8 = 0
	// AvailabilityStatusAccessHasBecomeAvaiable selects Access Has Become Available.
	AvailabilityStatusAccessHasBecomeAvaiable uint8 = 1
)

// NewAccessAvailabilityInformation creates a new AccessAvailabilityInformation IE.
// TS 29.244 V20.2.0 clause 8.2.153.
func NewAccessAvailabilityInformation(status, accessType uint8) *IE {
	if status > 1 || accessType > 1 {
		return newInvalidIE(AccessAvailabilityInformation, ErrInvalidValue)
	}
	return newUint8ValIE(AccessAvailabilityInformation, status<<2|accessType)
}

// AccessAvailabilityInformation returns AccessAvailabilityInformation in uint8 if the type of IE matches.
func (i *IE) AccessAvailabilityInformation() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case AccessAvailabilityInformation:
		return i.valueAsUint8Masked(0x0f)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// AvailabilityStatus returns AvailabilityStatus in uint8 if the type of IE matches.
func (i *IE) AvailabilityStatus() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.AccessAvailabilityInformation()
	if err != nil {
		return 0, err
	}

	return (v >> 2) & 0x03, nil
}

// AccessType returns AccessType in uint8 if the type of IE matches.
func (i *IE) AccessType() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.AccessAvailabilityInformation()
	if err != nil {
		return 0, err
	}

	return v & 0x03, nil
}
