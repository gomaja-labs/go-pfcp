// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewPFCPASReqFlags creates a new PFCPASReqFlags IE.
// TS 29.244 V20.2.0 clause 8.2.178.
func NewPFCPASReqFlags(flag uint8) *IE {
	return newUint8ValIE(PFCPASReqFlags, flag)
}

// PFCPASReqFlags returns PFCPASReqFlags in uint8 if the type of IE matches.
func (i *IE) PFCPASReqFlags() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.Type != PFCPASReqFlags {
		return 0, &InvalidTypeError{Type: i.Type}
	}

	return i.valueAsUint8Masked(0x01)
}

// HasUUPSI reports whether an IE has UUPSI bit.
func (i *IE) HasUUPSI() bool {
	// TS 29.244 V20.2.0 clause 8.2.134, octet 5 bit 2.
	if i != nil && i.Type == PFCPASRspFlags {
		return payloadFlag(i, PFCPASRspFlags, 0, 0x02)
	}

	if i == nil {
		return false
	}

	v, err := i.PFCPASReqFlags()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
