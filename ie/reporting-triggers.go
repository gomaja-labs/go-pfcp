// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"
)

// NewReportingTriggers creates a new ReportingTriggers IE.
// TS 29.244 V20.2.0 clause 8.2.19.
func NewReportingTriggers(flags ...uint8) *IE {
	if len(flags) > 3 || !addedAnyBit(flags) || len(flags) == 3 && flags[2]&^0x03 != 0 {
		return newInvalidIE(ReportingTriggers, ErrInvalidValue)
	}
	if len(flags) == 1 {
		return New(ReportingTriggers, []byte{flags[0], 0})
	}
	return New(ReportingTriggers, flags)
}

// ReportingTriggers returns ReportingTriggers in []byte if the type of IE matches.
func (i *IE) ReportingTriggers() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case ReportingTriggers:
		if len(i.Payload) < 2 {
			return nil, io.ErrUnexpectedEOF
		}

		return i.Payload, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// HasLIUSA reports whether an IE has LIUSA bit.
func (i *IE) HasLIUSA() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has8thBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has3rdBit(v[1])
	default:
		return false
	}
}

// HasDROTH reports whether an IE has DROTH bit.
func (i *IE) HasDROTH() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has7thBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has7thBit(v[0])
	default:
		return false
	}
}

// HasSTOPT reports whether an IE has STOPT bit.
func (i *IE) HasSTOPT() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has6thBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has6thBit(v[0])
	default:
		return false
	}
}

// HasSTART reports whether an IE has START bit.
func (i *IE) HasSTART() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has5thBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has5thBit(v[0])
	default:
		return false
	}
}

// HasQUHTI reports whether an IE has QUHTI bit.
func (i *IE) HasQUHTI() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has4thBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has4thBit(v[0])
	default:
		return false
	}
}

// HasTIMTH reports whether an IE has TIMTH bit.
func (i *IE) HasTIMTH() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has3rdBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has3rdBit(v[0])
	default:
		return false
	}
}

// HasVOLTH reports whether an IE has VOLTH bit.
func (i *IE) HasVOLTH() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has2ndBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has2ndBit(v[0])
	default:
		return false
	}
}

// HasPERIO reports whether an IE has PERIO bit.
func (i *IE) HasPERIO() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has1stBit(v[0])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has1stBit(v[0])
	case ReportingFrequency:
		v, err := i.ReportingFrequency()
		if err != nil {
			return false
		}
		return has2ndBit(v)
	default:
		return false
	}
}

// HasQUVTI reports whether an IE has QUVTI bit.
func (i *IE) HasQUVTI() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has8thBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		if len(v) < 3 {
			// The 3rd byte only appears in R16 or newer R15
			// This is for backward-compatibility with older R15
			return false
		}
		return has4thBit(v[2])
	default:
		return false
	}
}

// HasIPMJL reports whether an IE has IPMJL bit.
func (i *IE) HasIPMJL() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has7thBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		if len(v) < 3 {
			// The 3rd byte only appears in R16 or newer R15
			// This is for backward-compatibility with older R15
			return false
		}
		return has3rdBit(v[2])
	default:
		return false
	}
}

// HasEVEQU reports whether an IE has EVEQU bit.
func (i *IE) HasEVEQU() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has6thBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		if len(v) < 3 {
			// The 3rd byte only appears in R16 or newer R15
			// This is for backward-compatibility with older R15
			return false
		}
		return has1stBit(v[2])
	default:
		return false
	}
}

// HasEVETH reports whether an IE has EVETH bit.
func (i *IE) HasEVETH() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has5thBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has8thBit(v[1])
	default:
		return false
	}
}

// HasMACAR reports whether an IE has MACAR bit.
func (i *IE) HasMACAR() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has4thBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has7thBit(v[1])
	default:
		return false
	}
}

// HasENVCL reports whether an IE has ENVCL bit.
func (i *IE) HasENVCL() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has3rdBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has6thBit(v[1])
	default:
		return false
	}
}

// HasTIMQU reports whether an IE has TIMQU bit.
func (i *IE) HasTIMQU() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has2ndBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has2ndBit(v[1])
	default:
		return false
	}
}

// HasVOLQU reports whether an IE has VOLQU bit.
func (i *IE) HasVOLQU() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		return has1stBit(v[1])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		return has1stBit(v[1])
	default:
		return false
	}
}

// HasUPINT reports whether an IE has UPINT bit.
func (i *IE) HasUPINT() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		if len(v) < 3 {
			// The 3rd byte only appears in R16
			// This is for backward-compatibility with R15
			return false
		}
		return has2ndBit(v[2])
	case UsageReportTrigger:
		v, err := i.UsageReportTrigger()
		if err != nil {
			return false
		}
		if len(v) < 3 {
			// The 3rd byte only appears in R16 or newer R15
			// This is for backward-compatibility with older R15
			return false
		}
		return has6thBit(v[2])
	default:
		return false
	}
}

// HasREEMR reports whether an IE has REEMR bit.
func (i *IE) HasREEMR() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case ReportingTriggers:
		v, err := i.ReportingTriggers()
		if err != nil {
			return false
		}
		if len(v) < 3 {
			// The 3rd byte only appears in R16
			// This is for backward-compatibility with R15
			return false
		}
		return has1stBit(v[2])
	default:
		return false
	}
}
