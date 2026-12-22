// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewWeight creates a new Weight IE.
// TS 29.244 V20.2.0 clause 8.2.126.
func NewWeight(weight uint8) *IE {
	if weight > 100 {
		return newInvalidIE(Weight, ErrInvalidValue)
	}
	return newUint8ValIE(Weight, weight)
}

// Weight returns Weight in uint8 if the type of IE matches.
func (i *IE) Weight() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case Weight:
		v, err := i.ValueAsUint8()
		if v > 100 {
			v = 0
		}
		return v, err
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}
