// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewQoSReportTrigger creates a new QoSReportTrigger IE.
// TS 29.244 V20.2.0 clause 8.2.165.
func NewQoSReportTrigger(per, thr, ire bool) *IE {
	return newUint8ValIE(QoSReportTrigger, flagBit(per, 1)|flagBit(thr, 2)|flagBit(ire, 4))
}

// QoSReportTrigger returns QoSReportTrigger in uint8 if the type of IE matches.
func (i *IE) QoSReportTrigger() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case QoSReportTrigger:
		return i.valueAsUint8Masked(0x07)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}

}

// HasIRE reports whether an IE has IRE bit.
func (i *IE) HasIRE() bool {
	if i == nil {
		return false
	}

	v, err := i.QoSReportTrigger()
	if err != nil {
		return false
	}

	return has3rdBit(v)
}

// HasTHR reports whether an IE has THR bit.
func (i *IE) HasTHR() bool {
	if i == nil {
		return false
	}

	v, err := i.QoSReportTrigger()
	if err != nil {
		return false
	}

	return has2ndBit(v)
}

// HasPER reports whether an IE has PER bit.
func (i *IE) HasPER() bool {
	if i == nil {
		return false
	}

	v, err := i.QoSReportTrigger()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
