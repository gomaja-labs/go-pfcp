// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"bytes"
	"io"
	"net"
)

// NewSourceIPAddress creates a new SourceIPAddress IE.
func NewSourceIPAddress(v4, v6 net.IP, mpl uint8) *IE {
	fields := NewSourceIPAddressFields(v4, v6, mpl)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(SourceIPAddress, err)
	}

	return New(SourceIPAddress, b)
}

// SourceIPAddress returns SourceIPAddress in structured format if the type of IE matches.
func (i *IE) SourceIPAddress() (*SourceIPAddressFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case SourceIPAddress:
		fields, err := ParseSourceIPAddressFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// SourceIPAddressFields represents a fields contained in SourceIPAddress IE.
type SourceIPAddressFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// IPv4Address is the IPv4 address, when present.
	IPv4Address net.IP
	// IPv6Address is the IPv6 address, when present.
	IPv6Address net.IP
	// MaskPrefixLength is the encoded mask prefix length in bits.
	MaskPrefixLength uint8
}

// NewSourceIPAddressFields creates a new NewSourceIPAddressFields.
func NewSourceIPAddressFields(v4, v6 net.IP, mpl uint8) *SourceIPAddressFields {
	f := &SourceIPAddressFields{Flags: 0x00}

	if v4 != nil {
		f.SetIPv4Flag()
		f.IPv4Address = v4
	}
	if v6 != nil {
		f.SetIPv6Flag()
		f.IPv6Address = v6
	}

	if mpl != 0 {
		f.SetMPLFlag()
		f.MaskPrefixLength = mpl
	}

	return f
}

// HasMPL reports whether MPL flag is set.
func (f *SourceIPAddressFields) HasMPL() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetMPLFlag sets MPL flag in SourceIPAddress.
func (f *SourceIPAddressFields) SetMPLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasIPv4 reports whether IPv4 flag is set.
func (f *SourceIPAddressFields) HasIPv4() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetIPv4Flag sets IPv4 flag in SourceIPAddress.
func (f *SourceIPAddressFields) SetIPv4Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasIPv6 reports whether IPv6 flag is set.
func (f *SourceIPAddressFields) HasIPv6() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetIPv6Flag sets IPv6 flag in SourceIPAddress.
func (f *SourceIPAddressFields) SetIPv6Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseSourceIPAddressFields parses b into SourceIPAddressFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseSourceIPAddressFields(b []byte) (*SourceIPAddressFields, error) {
	f := &SourceIPAddressFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// TS 29.244 V20.2.0 clause 8.2.138: MPL is a single optional octet.
// The decoded fields retain no references to b.
func (f *SourceIPAddressFields) UnmarshalBinary(b []byte) error {
	return f.unmarshalBorrowed(bytes.Clone(b))
}

func (f *SourceIPAddressFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp SourceIPAddressFields

	l := len(b)
	// TS 29.244 V20.2.0 clause 8.2.138: only flags are unconditional.
	if l < 1 {
		return io.ErrUnexpectedEOF
	}

	// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.138: ignore spare bits.
	tmp.Flags = b[0] & 7
	offset := 1

	if tmp.HasIPv4() {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv4Address = net.IP(b[offset : offset+4 : offset+4])
		offset += 4
	}

	if tmp.HasIPv6() {
		if l < offset+16 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv6Address = net.IP(b[offset : offset+16 : offset+16])
		offset += 16
	}

	if tmp.HasMPL() {
		if l <= offset {
			return io.ErrUnexpectedEOF
		}
		tmp.MaskPrefixLength = b[offset]
	}

	if !tmp.validPrefix() {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of SourceIPAddressFields.
func (f *SourceIPAddressFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// TS 29.244 V20.2.0 clause 8.2.138.
func (f *SourceIPAddressFields) validPrefix() bool {
	if !f.HasMPL() {
		return f.MaskPrefixLength == 0
	}
	if f.HasIPv4() {
		return f.MaskPrefixLength <= 32
	}
	return f.HasIPv6() && f.MaskPrefixLength <= 128
}

// MarshalTo writes the encoded fields to b.
func (f *SourceIPAddressFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	// TS 29.244 V20.2.0 clause 8.2.138: validate address presence and family.
	if !f.validPrefix() || f.Flags&^uint8(7) != 0 || !ipv4FieldValid(f.IPv4Address, f.HasIPv4()) || !ipv6FieldValid(f.IPv6Address, f.HasIPv6()) {
		return ErrInvalidValue
	}
	if f.MarshalLen() > 65535 {
		return ErrInvalidLength
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}

	l := len(b)
	if l < 1 {
		return io.ErrShortBuffer
	}

	b[0] = f.Flags
	offset := 1

	if f.HasIPv4() {
		if l < offset+4 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+4], f.IPv4Address.To4())
		offset += 4
	}

	if f.HasIPv6() {
		if l < offset+16 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+16], f.IPv6Address.To16())
		offset += 16
	}

	if f.HasMPL() {
		if l <= offset {
			return io.ErrShortBuffer
		}
		b[offset] = f.MaskPrefixLength
	}

	return nil
}

// MarshalLen returns field length in integer.
func (f *SourceIPAddressFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 1
	if f.HasIPv4() {
		l += 4
	}
	if f.HasIPv6() {
		l += 16
	}
	if f.HasMPL() {
		l++
	}

	return l
}
