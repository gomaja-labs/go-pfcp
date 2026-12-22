// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewNumberOfReports creates a new NumberOfReports IE.
// TS 29.244 V20.2.0 clause 8.2.133.
func NewNumberOfReports(num uint16) *IE {
	if num == 0 {
		return newInvalidIE(NumberOfReports, ErrInvalidValue)
	}
	return newUint16ValIE(NumberOfReports, num)
}

// NumberOfReports returns NumberOfReports in uint16 if the type of IE matches.
func (i *IE) NumberOfReports() (uint16, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case NumberOfReports:
		v, err := i.ValueAsUint16()
		if err == nil && v == 0 {
			return 0, &DecodeError{Type: NumberOfReports, Err: ErrInvalidValue}
		}
		return v, err
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}
