// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"bytes"
	"io"
	"net"
)

// NewUEIPAddress creates a new UEIPAddress IE.
func NewUEIPAddress(flags uint8, v4, v6 string, v6d, v6pl uint8) *IE {
	fields := NewUEIPAddressFields(flags, v4, v6, v6d, v6pl)
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(UEIPAddress, err)
	}

	return New(UEIPAddress, b)
}

// UEIPAddress returns UEIPAddress in *UEIPAddressFields if the type of IE matches.
func (i *IE) UEIPAddress() (*UEIPAddressFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case UEIPAddress:
		fields, err := ParseUEIPAddressFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// HasCHV4 reports whether an IE has CHV4 bit.
// This bit has been introduced in release 16.2
// with the removal of the bit CH at the same position.
func (i *IE) HasCHV4() bool {
	if i == nil {
		return false
	}

	if i.Type != UEIPAddress {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has5thBit(i.Payload[0])
}

// HasCHV6 reports whether an IE has CHV6 bit.
// This bit has been introduced in release 16.2
func (i *IE) HasCHV6() bool {
	if i == nil {
		return false
	}

	if i.Type != UEIPAddress {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has6thBit(i.Payload[0])
}

// HasIP6PL reports whether an IE has IP6PL bit.
// This bit has been introduced in release 16.2
func (i *IE) HasIP6PL() bool {
	// TS 29.244 V20.2.0 clause 8.2.25, octet 8 bit 6.
	if i != nil && i.Type == UPFunctionFeatures {
		return payloadFlag(i, UPFunctionFeatures, 3, 0x20)
	}

	if i == nil {
		return false
	}

	if i.Type != UEIPAddress {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has7thBit(i.Payload[0])
}

// HasIPv6D reports whether an IE has IPv6D bit.
func (i *IE) HasIPv6D() bool {
	if i == nil {
		return false
	}

	if i.Type != UEIPAddress {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has4thBit(i.Payload[0])
}

// HasSD reports whether an IE has SD bit.
func (i *IE) HasSD() bool {
	if i == nil {
		return false
	}

	if i.Type != UEIPAddress {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has3rdBit(i.Payload[0])
}

// UEIPAddressFields represents a fields contained in UEIPAddress IE.
type UEIPAddressFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// IPv4Address is the IPv4 address, when present.
	IPv4Address net.IP
	// IPv6Address is the IPv6 address, when present.
	IPv6Address net.IP
	// IPv6PrefixDelegationBits is the IPv6 prefix delegation bits.
	IPv6PrefixDelegationBits uint8
	// IPv6PrefixLength is the encoded IPv6 prefix length in bits.
	IPv6PrefixLength uint8
}

// NewUEIPAddressFields creates a new UEIPAddressFields.
func NewUEIPAddressFields(flags uint8, v4, v6 string, v6d, v6pl uint8) *UEIPAddressFields {
	f := &UEIPAddressFields{Flags: flags}

	f.IPv4Address = parseIPArgument(v4)

	f.IPv6Address = parseIPArgument(v6)

	f.IPv6PrefixDelegationBits = v6d
	f.IPv6PrefixLength = v6pl

	return f
}

// ParseUEIPAddressFields parses b into UEIPAddressFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseUEIPAddressFields(b []byte) (*UEIPAddressFields, error) {
	f := &UEIPAddressFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *UEIPAddressFields) UnmarshalBinary(b []byte) error {
	return f.unmarshalBorrowed(bytes.Clone(b))
}

func (f *UEIPAddressFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp UEIPAddressFields

	l := len(b)
	if l < 1 {
		return io.ErrUnexpectedEOF
	}

	// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.62: ignore spare bits.
	tmp.Flags = b[0] & 127
	if !tmp.validFlags() {
		return ErrInvalidValue
	}
	offset := 1

	if has2ndBit(tmp.Flags) && !has5thBit(tmp.Flags) {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv4Address = net.IP(b[offset : offset+4 : offset+4]).To4()
		offset += 4
	}

	if has1stBit(tmp.Flags) && !has6thBit(tmp.Flags) {
		if l < offset+16 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv6Address = net.IP(b[offset : offset+16 : offset+16]).To16()
		offset += 16
	}

	if has4thBit(tmp.Flags) {
		if l < offset+1 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv6PrefixDelegationBits = b[offset]
	}

	if has7thBit(tmp.Flags) {
		if l < offset+1 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv6PrefixLength = b[offset]
	}

	if !tmp.validPrefix() {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of UEIPAddressFields.
func (f *UEIPAddressFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// TS 29.244 V20.2.0 clause 8.2.62. A family may be explicit or chosen.
// IPv6D and IP6PL are alternatives and both require IPv6.
func (f *UEIPAddressFields) validFlags() bool {
	return f.Flags&128 == 0 && f.Flags&0x12 != 0x12 && f.Flags&0x21 != 0x21 &&
		f.Flags&0x48 != 0x48 && (f.Flags&0x48 == 0 || f.Flags&0x21 != 0)
}

func (f *UEIPAddressFields) validPrefix() bool {
	return f.IPv6PrefixDelegationBits <= 64 && f.IPv6PrefixLength <= 128 &&
		(has4thBit(f.Flags) || f.IPv6PrefixDelegationBits == 0) &&
		(has7thBit(f.Flags) || f.IPv6PrefixLength == 0)
}

// MarshalTo writes the encoded fields to b.
func (f *UEIPAddressFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.validFlags() || !f.validPrefix() || !ipv4FieldValid(f.IPv4Address, has2ndBit(f.Flags)) || !ipv6FieldValid(f.IPv6Address, has1stBit(f.Flags)) {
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

	if has2ndBit(f.Flags) && !has5thBit(f.Flags) {
		if f.IPv4Address.To4() == nil {
			return ErrMalformed
		}
		copy(b[offset:offset+4], f.IPv4Address.To4())
		offset += 4
	}

	if has1stBit(f.Flags) && !has6thBit(f.Flags) {
		if f.IPv6Address.To16() == nil {
			return ErrMalformed
		}
		copy(b[offset:offset+16], f.IPv6Address.To16())
		offset += 16
	}

	if has4thBit(f.Flags) {
		b[offset] = f.IPv6PrefixDelegationBits
		offset++
	}

	if has7thBit(f.Flags) {
		b[offset] = f.IPv6PrefixLength
	}

	return nil
}

// MarshalLen returns field length in integer.
func (f *UEIPAddressFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 1
	if has2ndBit(f.Flags) && !has5thBit(f.Flags) {
		l += 4
	}
	if has1stBit(f.Flags) && !has6thBit(f.Flags) {
		l += 16
	}
	if has4thBit(f.Flags) {
		l++
	}
	if has7thBit(f.Flags) {
		l++
	}

	return l
}
