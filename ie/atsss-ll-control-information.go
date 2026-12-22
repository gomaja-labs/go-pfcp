// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewATSSSLLControlInformation creates a new ATSSSLLControlInformation IE.
// TS 29.244 V20.2.0 clause 8.2.155.
func NewATSSSLLControlInformation(lli bool) *IE {
	return newUint8ValIE(ATSSSLLControlInformation, flagBit(lli, 1))
}

// ATSSSLLControlInformation returns ATSSSLLControlInformation in uint8 if the type of IE matches.
func (i *IE) ATSSSLLControlInformation() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case ATSSSLLControlInformation:
		return i.valueAsUint8Masked(0x01)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasLLI reports whether an IE has LLI bit.
func (i *IE) HasLLI() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ATSSSLLControlInformation, ATSSSLLInformation:
		if len(i.Payload) < 1 {
			return false
		}

		return has1stBit(i.Payload[0])
	default:
		return false
	}
}
