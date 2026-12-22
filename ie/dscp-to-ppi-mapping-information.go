package ie

import "io"

// DSCPToPPIMappingInformationFields is the structured value of DSCPToPPIMappingInformation.
// TS 29.244 V20.2.0 clause 8.2.214.
// PPI occupies three bits in octet 5 and each following octet contains one
// six-bit DSCP. The list contains 1 to 63 values. Extension octets cannot be
// distinguished from DSCP values because no count or terminator is encoded.
type DSCPToPPIMappingInformationFields struct {
	// PPI is the paging policy indicator.
	PPI uint8
	// DSCP contains the differentiated services code points.
	DSCP []uint8
}

// NewDSCPToPPIMappingInformation creates an IE, retaining invalid arguments as an encoding error.
// TS 29.244 V20.2.0 clause 8.2.214.
func NewDSCPToPPIMappingInformation(fields DSCPToPPIMappingInformationFields) *IE {

	b, err := fields.Marshal()
	return addedFieldsIE(DSCPToPPIMappingInformation, b, err)
}

// DSCPToPPIMappingInformation returns the PPI and all DSCP values.
// The payload has no distinguishable extension boundary.
// TS 29.244 V20.2.0 clauses 8.2.214 and 8.1.2.
func (i *IE) DSCPToPPIMappingInformation() (*DSCPToPPIMappingInformationFields, error) {
	b, e := addedValuePayload(i, DSCPToPPIMappingInformation, 0, false)
	if e != nil {
		return nil, e
	}
	f, e := ParseDSCPToPPIMappingInformationFields(b)
	if e != nil {
		return nil, &DecodeError{Type: DSCPToPPIMappingInformation, Err: e}
	}
	return f, nil
}

// ParseDSCPToPPIMappingInformationFields decodes fields according to clause 8.2.214.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseDSCPToPPIMappingInformationFields(b []byte) (*DSCPToPPIMappingInformationFields, error) {
	f := &DSCPToPPIMappingInformationFields{}
	if e := f.UnmarshalBinary(b); e != nil {
		return nil, e
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *DSCPToPPIMappingInformationFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp DSCPToPPIMappingInformationFields
	if len(b) < 2 || len(b) > 64 {
		return ErrMalformed
	}
	tmp.PPI = b[0] & 7
	tmp.DSCP = make([]uint8, len(b)-1)
	for j, v := range b[1:] {
		tmp.DSCP[j] = v & 63
	}
	*f = tmp
	return nil
}

func (f *DSCPToPPIMappingInformationFields) valid() bool {
	return f.PPI <= 7 && len(f.DSCP) >= 1 && len(f.DSCP) <= 63 && f.validDSCP()
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *DSCPToPPIMappingInformationFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid() {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *DSCPToPPIMappingInformationFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return 1 + len(f.DSCP)
}

// MarshalTo writes the fields to b.
func (f *DSCPToPPIMappingInformationFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.valid() {
		return ErrInvalidValue
	}
	n := f.MarshalLen()
	if len(b) < n {
		return io.ErrShortBuffer
	}
	f.appendTo(b[:0:n])
	return nil
}

func (f *DSCPToPPIMappingInformationFields) appendTo(b []byte) []byte {
	b = append(b, f.PPI)
	b = append(b, f.DSCP...)
	return b
}

func (f *DSCPToPPIMappingInformationFields) validDSCP() bool {
	for _, v := range f.DSCP {
		if v > 63 {
			return false
		}
	}
	return true
}
