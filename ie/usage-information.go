// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewUsageInformation creates a new UsageInformation IE.
// TS 29.244 V20.2.0 clause 8.2.59.
func NewUsageInformation(ube, uae, aft, bef bool) *IE {
	return newUint8ValIE(UsageInformation, flagBit(bef, 1)|flagBit(aft, 2)|flagBit(uae, 4)|flagBit(ube, 8))
}

// UsageInformation returns UsageInformation in uint8 if the type of IE matches.
func (i *IE) UsageInformation() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case UsageInformation:
		return i.valueAsUint8Masked(0x0f)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasUBE reports whether and IE has UBE bit.
func (i *IE) HasUBE() bool {
	if i == nil {
		return false
	}

	v, err := i.UsageInformation()
	if err != nil {
		return false
	}

	return has4thBit(v)
}

// HasUAE reports whether and IE has UAE bit.
func (i *IE) HasUAE() bool {
	if i == nil {
		return false
	}

	v, err := i.UsageInformation()
	if err != nil {
		return false
	}

	return has3rdBit(v)
}

// HasAFT reports whether and IE has AFT bit.
func (i *IE) HasAFT() bool {
	if i == nil {
		return false
	}

	v, err := i.UsageInformation()
	if err != nil {
		return false
	}

	return has2ndBit(v)
}

// HasBEF reports whether and IE has BEF bit.
func (i *IE) HasBEF() bool {
	if i == nil {
		return false
	}

	v, err := i.UsageInformation()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
