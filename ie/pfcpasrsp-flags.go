// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewPFCPASRspFlags creates a new PFCPASRspFlags IE.
// TS 29.244 V20.2.0 clause 8.2.134.
func NewPFCPASRspFlags(flag uint8) *IE {
	return newUint8ValIE(PFCPASRspFlags, flag)
}

// PFCPASRspFlags returns PFCPASRspFlags in uint8 if the type of IE matches.
func (i *IE) PFCPASRspFlags() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.Type != PFCPASRspFlags {
		return 0, &InvalidTypeError{Type: i.Type}
	}

	return i.valueAsUint8Masked(0x03)
}

// HasPSREI reports whether an IE has PSREI bit.
func (i *IE) HasPSREI() bool {
	if i == nil {
		return false
	}

	v, err := i.PFCPASRspFlags()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
