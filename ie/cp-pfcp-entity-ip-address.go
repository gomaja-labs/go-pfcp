// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"bytes"
	"io"
	"net"
)

// NewCPPFCPEntityIPAddress creates a new CPPFCPEntityIPAddress IE.
func NewCPPFCPEntityIPAddress(v4, v6 net.IP) *IE {
	fields := NewCPPFCPEntityIPAddressFields(v4, v6)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(CPPFCPEntityIPAddress, err)
	}

	return New(CPPFCPEntityIPAddress, b)
}

// CPPFCPEntityIPAddress returns CPPFCPEntityIPAddress in structured format if the type of IE matches.
func (i *IE) CPPFCPEntityIPAddress() (*CPPFCPEntityIPAddressFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case CPPFCPEntityIPAddress:
		fields, err := ParseCPPFCPEntityIPAddressFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// CPPFCPEntityIPAddressFields represents a fields contained in CPPFCPEntityIPAddress IE.
type CPPFCPEntityIPAddressFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// TEID is the tunnel endpoint identifier.
	TEID uint32
	// IPv4Address is the IPv4 address, when present.
	IPv4Address net.IP
	// IPv6Address is the IPv6 address, when present.
	IPv6Address net.IP
	// ChooseID is the choose identifier, when its presence bit is set.
	ChooseID []byte
}

// NewCPPFCPEntityIPAddressFields creates a new NewCPPFCPEntityIPAddressFields.
func NewCPPFCPEntityIPAddressFields(v4, v6 net.IP) *CPPFCPEntityIPAddressFields {
	f := &CPPFCPEntityIPAddressFields{}

	if v4 != nil {
		f.IPv4Address = v4
		f.SetIPv4Flag()
	}
	if v6 != nil {
		f.IPv6Address = v6
		f.SetIPv6Flag()
	}

	return f
}

// HasIPv4 reports whether IPv4 flag is set.
func (f *CPPFCPEntityIPAddressFields) HasIPv4() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetIPv4Flag sets IPv4 flag in CPPFCPEntityIPAddress.
func (f *CPPFCPEntityIPAddressFields) SetIPv4Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasIPv6 reports whether IPv6 flag is set.
func (f *CPPFCPEntityIPAddressFields) HasIPv6() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetIPv6Flag sets IPv6 flag in CPPFCPEntityIPAddress.
func (f *CPPFCPEntityIPAddressFields) SetIPv6Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseCPPFCPEntityIPAddressFields parses b into CPPFCPEntityIPAddressFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseCPPFCPEntityIPAddressFields(b []byte) (*CPPFCPEntityIPAddressFields, error) {
	f := &CPPFCPEntityIPAddressFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *CPPFCPEntityIPAddressFields) UnmarshalBinary(b []byte) error {
	return f.unmarshalBorrowed(bytes.Clone(b))
}

func (f *CPPFCPEntityIPAddressFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp CPPFCPEntityIPAddressFields

	l := len(b)
	if l < 1 {
		return io.ErrUnexpectedEOF
	}

	// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.135: ignore spare bits.
	tmp.Flags = b[0] & 3
	if tmp.Flags&3 == 0 {
		return ErrInvalidValue
	}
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
	}

	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of CPPFCPEntityIPAddressFields.
func (f *CPPFCPEntityIPAddressFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalTo writes the encoded fields to b.
func (f *CPPFCPEntityIPAddressFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	// TS 29.244 V20.2.0 clause 8.2.135: validate address presence and family.
	if f.TEID != 0 || f.ChooseID != nil || f.Flags&^uint8(3) != 0 || f.Flags&3 == 0 || !ipv4FieldValid(f.IPv4Address, f.HasIPv4()) || !ipv6FieldValid(f.IPv6Address, f.HasIPv6()) {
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

	if f.IPv4Address != nil {
		if l < offset+4 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+4], f.IPv4Address.To4())
		offset += 4
	}
	if f.IPv6Address != nil {
		if l < offset+16 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+16], f.IPv6Address.To16())
	}

	return nil
}

// MarshalLen returns field length in integer.
func (f *CPPFCPEntityIPAddressFields) MarshalLen() int {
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

	return l
}
