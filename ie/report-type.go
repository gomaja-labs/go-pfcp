// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// Report types defined in TS 29.244 V20.2.0 clause 8.2.21.
const (
	// ReportTypeDLDR selects DLDR.
	ReportTypeDLDR uint8 = 0x01
	// ReportTypeUSAR selects USAR.
	ReportTypeUSAR uint8 = 0x02
	// ReportTypeERIR selects ERIR.
	ReportTypeERIR uint8 = 0x04
	// ReportTypeUPIR selects UPIR.
	ReportTypeUPIR uint8 = 0x08
	// ReportTypeTMIR selects TMIR.
	ReportTypeTMIR uint8 = 0x10
	// ReportTypeSESR selects SESR.
	ReportTypeSESR uint8 = 0x20
	// ReportTypeUISR selects UISR.
	ReportTypeUISR uint8 = 0x40
)

// NewReportType creates a new ReportType IE.
func NewReportType(flags uint8) *IE {
	if flags == 0 || flags&^0x7f != 0 {
		return newInvalidIE(ReportType, ErrInvalidValue)
	}
	return newUint8ValIE(ReportType, flags)
}

// ReportType returns known flags. A zero value is accepted on receipt for
// interoperability with peers that send reports without a selected type.
func (i *IE) ReportType() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.Type != ReportType {
		return 0, &InvalidTypeError{Type: i.Type}
	}

	return i.valueAsUint8Masked(0x7f)
}

// HasUPIR reports whether an IE has UPIR bit.
func (i *IE) HasUPIR() bool {
	if i == nil {
		return false
	}

	v, err := i.ReportType()
	if err != nil {
		return false
	}

	return has4thBit(v)
}

// HasERIR reports whether an IE has ERIR bit.
func (i *IE) HasERIR() bool {
	if i == nil {
		return false
	}

	v, err := i.ReportType()
	if err != nil {
		return false
	}

	return has3rdBit(v)
}

// HasUSAR reports whether an IE has USAR bit.
func (i *IE) HasUSAR() bool {
	if i == nil {
		return false
	}

	v, err := i.ReportType()
	if err != nil {
		return false
	}

	return has2ndBit(v)
}

// HasDLDR reports whether an IE has DLDR bit.
func (i *IE) HasDLDR() bool {
	if i == nil {
		return false
	}

	v, err := i.ReportType()
	if err != nil {
		return false
	}

	return has1stBit(v)
}

// HasTMIR reports whether the TMIR flag is set.
// TS 29.244 V20.2.0 clause 8.2.21, octet 5 bit 5.
func (i *IE) HasTMIR() bool { return payloadFlag(i, ReportType, 0, 0x10) }

// HasSESR reports whether the SESR flag is set.
// TS 29.244 V20.2.0 clause 8.2.21, octet 5 bit 6.
func (i *IE) HasSESR() bool { return payloadFlag(i, ReportType, 0, 0x20) }

// HasUISR reports whether the UISR flag is set.
// TS 29.244 V20.2.0 clause 8.2.21, octet 5 bit 7.
func (i *IE) HasUISR() bool { return payloadFlag(i, ReportType, 0, 0x40) }
