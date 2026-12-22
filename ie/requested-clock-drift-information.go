// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewRequestedClockDriftInformation creates a new RequestedClockDriftInformation IE.
// TS 29.244 V20.2.0 clause 8.2.145.
func NewRequestedClockDriftInformation(rrto, rrcr bool) *IE {
	if !rrto && !rrcr {
		return newInvalidIE(RequestedClockDriftInformation, ErrInvalidValue)
	}
	return newUint8ValIE(RequestedClockDriftInformation, flagBit(rrto, 1)|flagBit(rrcr, 2))
}

// RequestedClockDriftInformation returns RequestedClockDriftInformation in uint8 if the type of IE matches.
func (i *IE) RequestedClockDriftInformation() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case RequestedClockDriftInformation:
		return i.valueAsUint8Masked(0x03)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasRRCR reports whether an IE has RRCR bit.
func (i *IE) HasRRCR() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case RequestedClockDriftInformation:
		if len(i.Payload) < 1 {
			return false
		}

		return has2ndBit(i.Payload[0])
	default:
		return false
	}
}

// HasRRTO reports whether an IE has RRTO bit.
func (i *IE) HasRRTO() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case RequestedClockDriftInformation:
		if len(i.Payload) < 1 {
			return false
		}

		return has1stBit(i.Payload[0])
	default:
		return false
	}
}
