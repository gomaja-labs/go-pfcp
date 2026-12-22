// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewMetric creates a new Metric IE.
// TS 29.244 V20.2.0 clause 8.2.34.
func NewMetric(metric uint8) *IE {
	if metric > 100 {
		return newInvalidIE(Metric, ErrInvalidValue)
	}
	return newUint8ValIE(Metric, metric)
}

// Metric returns Metric in uint8 if the type of IE matches.
func (i *IE) Metric() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case Metric:
		v, err := i.ValueAsUint8()
		if v > 100 {
			v = 0
		}
		return v, err
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}
