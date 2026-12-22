package ie

import (
	"io"
	"net/netip"
)

// CPIPAddressFlags identifies the address fields in clause 8.2.199.
type CPIPAddressFlags uint8

const (
	// CPIPAddressV6 marks the presence of an IPv6 address.
	CPIPAddressV6 CPIPAddressFlags = 1
	// CPIPAddressV4 marks the presence of an IPv4 address.
	CPIPAddressV4 CPIPAddressFlags = 2
)

// CPIPAddressFields is the structured value of CP IP Address.
// TS 29.244 V20.2.0 clause 8.2.199.
type CPIPAddressFields struct {
	// Flags contains the presence and option bits.
	Flags CPIPAddressFlags
	// IPv4Address is the IPv4 address, when present.
	IPv4Address netip.Addr
	// IPv6Address is the IPv6 address, when present.
	IPv6Address netip.Addr
}

// NewCPIPAddress creates a CP IP Address IE from its fields.
// TS 29.244 V20.2.0 clause 8.2.199.
func NewCPIPAddress(fields CPIPAddressFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(CPIPAddress, b, err)
}

// CPIPAddress returns the structured CP IP Address value.
// TS 29.244 V20.2.0 clauses 8.2.199 and 8.1.2.
func (i *IE) CPIPAddress() (*CPIPAddressFields, error) {
	b, err := addedValuePayload(i, CPIPAddress, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseCPIPAddressFields(b)
	if err != nil {
		return nil, &DecodeError{Type: CPIPAddress, Err: err}
	}
	return f, nil
}

// ParseCPIPAddressFields decodes the fields and rejects trailing octets.
// TS 29.244 V20.2.0 clauses 8.2.199 and 8.1.2.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseCPIPAddressFields(b []byte) (*CPIPAddressFields, error) {
	f := &CPIPAddressFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *CPIPAddressFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp CPIPAddressFields
	r := &addedReader{b: b}
	tmp.Flags = CPIPAddressFlags(r.u8() & 3)
	if tmp.Flags&CPIPAddressV4 != 0 {
		tmp.IPv4Address = r.ip(4)
	}
	if tmp.Flags&CPIPAddressV6 != 0 {
		tmp.IPv6Address = r.ip(16)
	}
	if r.err != nil {
		return r.err
	}

	if r.pos != len(b) {
		return ErrInvalidLength
	}
	if !tmp.valid(false) {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

func (f *CPIPAddressFields) valid(send bool) bool {
	return f.Flags >= 1 && f.Flags <= 3 &&
		((f.Flags&CPIPAddressV4 != 0 && addedAddressValid(f.IPv4Address, 32, send)) || (f.Flags&CPIPAddressV4 == 0 && !f.IPv4Address.IsValid())) &&
		((f.Flags&CPIPAddressV6 != 0 && addedAddressValid(f.IPv6Address, 128, send)) || (f.Flags&CPIPAddressV6 == 0 && !f.IPv6Address.IsValid()))
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *CPIPAddressFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid(true) {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *CPIPAddressFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return 1 + (f.IPv4Address.BitLen()+f.IPv6Address.BitLen())/8
}

// MarshalTo writes the fields to b.
func (f *CPIPAddressFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.valid(true) {
		return ErrInvalidValue
	}
	n := f.MarshalLen()
	if len(b) < n {
		return io.ErrShortBuffer
	}
	f.appendTo(b[:0:n])
	return nil
}

func (f *CPIPAddressFields) appendTo(b []byte) []byte {
	b = append(b, byte(f.Flags))
	if f.Flags&CPIPAddressV4 != 0 {
		b = append(b, f.IPv4Address.AsSlice()...)
	}
	if f.Flags&CPIPAddressV6 != 0 {
		b = append(b, f.IPv6Address.AsSlice()...)
	}
	return b
}
