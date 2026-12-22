// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewPFCPAssociationReleaseRequest creates a new PFCPAssociationReleaseRequest IE.
// TS 29.244 V20.2.0 clause 8.2.77.
func NewPFCPAssociationReleaseRequest(sarr, urss bool) *IE {
	return newUint8ValIE(PFCPAssociationReleaseRequest, flagBit(sarr, 1)|flagBit(urss, 2))
}

// PFCPAssociationReleaseRequest returns PFCPAssociationReleaseRequest in uint8 if the type of IE matches.
func (i *IE) PFCPAssociationReleaseRequest() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.Type != PFCPAssociationReleaseRequest {
		return 0, &InvalidTypeError{Type: i.Type}
	}

	return i.valueAsUint8Masked(0x03)
}

// HasURSS reports whether an IE has URSS bit.
func (i *IE) HasURSS() bool {
	if i == nil {
		return false
	}

	v, err := i.PFCPAssociationReleaseRequest()
	if err != nil {
		return false
	}

	return has2ndBit(v)
}

// HasSARR reports whether an IE has SARR bit.
func (i *IE) HasSARR() bool {
	if i == nil {
		return false
	}

	v, err := i.PFCPAssociationReleaseRequest()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
