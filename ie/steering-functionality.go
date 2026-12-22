// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// SteeringFunctionality definitions.
const (
	// SteeringFunctionalityATSSSLL selects ATSSSLL.
	SteeringFunctionalityATSSSLL uint8 = 0
	// SteeringFunctionalityMPTCP selects MPTCP.
	SteeringFunctionalityMPTCP uint8 = 1
)

// NewSteeringFunctionality accepts only the sender values 0..4 defined in
// TS 29.244 V20.2.0 Table 8.2.124-1. Values 5..15 are spare.
func NewSteeringFunctionality(sfunc uint8) *IE {
	if sfunc > SteeringFunctionalityMPQUICE {
		return newInvalidIE(SteeringFunctionality, ErrInvalidValue)
	}
	return newUint8ValIE(SteeringFunctionality, sfunc)
}

// SteeringFunctionality masks the spare upper nibble and returns the lower
// nibble, preserving spare values 5..15 for forward compatibility. Receivers
// ignore these values and continue processing (TS 29.244 V20.2.0 §7.6.8
// and Table 8.2.124-1).
func (i *IE) SteeringFunctionality() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case SteeringFunctionality:
		return i.valueAsUint8Masked(0x0f)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// TS 29.244 V20.2.0 Table 8.2.124-1.
const (
	// SteeringFunctionalityMPQUICUDP selects MPQUICUDP.
	SteeringFunctionalityMPQUICUDP uint8 = 2
	// SteeringFunctionalityMPQUICIP selects MPQUICIP.
	SteeringFunctionalityMPQUICIP uint8 = 3
	// SteeringFunctionalityMPQUICE selects MPQUICE.
	SteeringFunctionalityMPQUICE uint8 = 4
)
