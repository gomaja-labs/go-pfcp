// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewPFCPSRRspFlags creates a new PFCPSRRspFlags IE.
// TS 29.244 V20.2.0 clause 8.2.32.
func NewPFCPSRRspFlags(flag uint8) *IE {
	return newUint8ValIE(PFCPSRRspFlags, flag)
}

// PFCPSRRspFlags returns PFCPSRRspFlags in uint8 if the type of IE matches.
func (i *IE) PFCPSRRspFlags() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.Type != PFCPSRRspFlags {
		return 0, &InvalidTypeError{Type: i.Type}
	}

	return i.valueAsUint8Masked(0x01)
}
