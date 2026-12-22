package ie

import "io"

// VendorSpecificNodeReportTypeFields is the structured value of Vendor-Specific Node Report Type.
// TS 29.244 V20.2.0 clause 8.2.217.
type VendorSpecificNodeReportTypeFields struct {
	// EnterpriseID is the vendor enterprise identifier.
	EnterpriseID uint16
	// ReportTypes is the report types.
	ReportTypes []byte
}

// NewVendorSpecificNodeReportType creates a Vendor-Specific Node Report Type IE from its fields.
// TS 29.244 V20.2.0 clause 8.2.217.
func NewVendorSpecificNodeReportType(fields VendorSpecificNodeReportTypeFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(VendorSpecificNodeReportType, b, err)
}

// VendorSpecificNodeReportType returns the structured Vendor-Specific Node Report Type value.
// TS 29.244 V20.2.0 clauses 8.2.217 and 8.1.2.
func (i *IE) VendorSpecificNodeReportType() (*VendorSpecificNodeReportTypeFields, error) {
	b, err := addedValuePayload(i, VendorSpecificNodeReportType, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseVendorSpecificNodeReportTypeFields(b)
	if err != nil {
		return nil, &DecodeError{Type: VendorSpecificNodeReportType, Err: err}
	}
	return f, nil
}

// ParseVendorSpecificNodeReportTypeFields decodes the enterprise ID and the full vendor bitmask.
// TS 29.244 V20.2.0 clauses 8.2.217 and 8.1.2.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseVendorSpecificNodeReportTypeFields(b []byte) (*VendorSpecificNodeReportTypeFields, error) {
	f := &VendorSpecificNodeReportTypeFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *VendorSpecificNodeReportTypeFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp VendorSpecificNodeReportTypeFields
	r := &addedReader{b: b}
	tmp.EnterpriseID = r.u16()
	if r.err == nil {
		tmp.ReportTypes = append([]byte(nil), r.take(len(b)-r.pos)...)
	}
	if r.err != nil {
		return r.err
	}

	if !tmp.valid() {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

func (f *VendorSpecificNodeReportTypeFields) valid() bool {
	return len(f.ReportTypes) >= 1 && len(f.ReportTypes) <= 65533 && addedAnyBit(f.ReportTypes)
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *VendorSpecificNodeReportTypeFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid() {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *VendorSpecificNodeReportTypeFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return 2 + len(f.ReportTypes)
}

// MarshalTo writes the fields to b.
func (f *VendorSpecificNodeReportTypeFields) MarshalTo(b []byte) error {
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

func (f *VendorSpecificNodeReportTypeFields) appendTo(b []byte) []byte {
	b = addedPut16(b, f.EnterpriseID)
	b = append(b, f.ReportTypes...)
	return b
}
func addedAnyBit(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return true
		}
	}
	return false
}
