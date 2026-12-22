// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewCumulativeRateRatioThreshold creates a new CumulativeRateRatioThreshold IE.
// TS 29.244 V20.2.0 clause 8.2.148.
func NewCumulativeRateRatioThreshold(threshold int32) *IE {
	return newUint32ValIE(CumulativeRateRatioThreshold, uint32(threshold))
}

// CumulativeRateRatioThreshold returns CumulativeRateRatioThreshold in int32 if the type of IE matches.
func (i *IE) CumulativeRateRatioThreshold() (int32, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case CumulativeRateRatioThreshold:
		v, err := i.ValueAsUint32()
		return int32(v), err
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}
