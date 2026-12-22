// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewSTAG creates a new STAG IE.
func NewSTAG(flags, pcp, deiFlag uint8, cvid uint16) *IE {
	fields := NewSTAGFields(flags, pcp, deiFlag, cvid)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(STAG, err)
	}

	return New(STAG, b)
}

// STAG returns STAG in structured format if the type of IE matches.
func (i *IE) STAG() (*STAGFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case STAG:
		fields, err := ParseSTAGFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil

	case MACAddressesDetected:
		x, err := i.MACAddressesDetected()
		if err != nil {
			return nil, err
		}
		if len(x.STAG) == 0 {
			return nil, ErrIENotFound
		}
		return ParseSTAGFields(x.STAG)
	case MACAddressesRemoved:
		x, err := i.MACAddressesRemoved()
		if err != nil {
			return nil, err
		}
		if len(x.STAG) == 0 {
			return nil, ErrIENotFound
		}
		return ParseSTAGFields(x.STAG)
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// STAGFields represents the fields of the STAG IE.
type STAGFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// PCP is the three-bit priority code point.
	PCP uint8
	// DEIFlag is the one-bit drop eligible indicator.
	DEIFlag uint8
	// CVID is the twelve-bit VLAN identifier.
	CVID uint16
}

// NewSTAGFields creates the fields of a STAG IE.
func NewSTAGFields(flags, pcp, deiFlag uint8, cvid uint16) *STAGFields {
	return &STAGFields{
		Flags:   flags,
		PCP:     pcp,
		DEIFlag: deiFlag,
		CVID:    cvid,
	}
}

// HasVID reports whether VID flag is set.
func (f *STAGFields) HasVID() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetVIDFlag sets VID flag in STAG.
func (f *STAGFields) SetVIDFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasDEI reports whether DEI flag is set.
func (f *STAGFields) HasDEI() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetDEIFlag sets DEI flag in STAG.
func (f *STAGFields) SetDEIFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasPCP reports whether PCP flag is set.
func (f *STAGFields) HasPCP() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetPCPFlag sets PCP flag in STAG.
func (f *STAGFields) SetPCPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseSTAGFields parses b into STAGFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseSTAGFields(b []byte) (*STAGFields, error) {
	f := &STAGFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary decodes a STAG value, ignoring unselected fields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *STAGFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	v, err := decodeVLANTag(b)
	if err != nil {
		return err
	}
	*f = STAGFields(v)
	return nil
}

// Marshal returns the serialized bytes of STAGFields.
func (f *STAGFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalTo writes the three-octet STAG value to b.
func (f *STAGFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	return marshalVLANTag(b, CTAGFields(*f))
}

// MarshalLen returns field length in integer.
func (f *STAGFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	return 3
}
