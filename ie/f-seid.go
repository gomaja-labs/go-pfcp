// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
)

// NewFSEID creates a new FSEID IE.
func NewFSEID(seid uint64, v4, v6 net.IP) *IE {
	fields := NewFSEIDFields(seid, v4, v6)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(FSEID, err)
	}

	return New(FSEID, b)
}

// FSEID returns FSEID in structured format if the type of IE matches.
func (i *IE) FSEID() (*FSEIDFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	if i.Type != FSEID {
		return nil, &InvalidTypeError{Type: i.Type}
	}

	fields, err := ParseFSEIDFields(i.Payload)
	if err != nil {
		return nil, err
	}

	return fields, nil
}

// FSEIDFields represents a fields contained in FSEID IE.
type FSEIDFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// SEID is the session endpoint identifier.
	SEID uint64
	// IPv4Address is the IPv4 address, when present.
	IPv4Address net.IP
	// IPv6Address is the IPv6 address, when present.
	IPv6Address net.IP
}

// NewFSEIDFields creates a new NewFSEIDFields.
func NewFSEIDFields(seid uint64, v4, v6 net.IP) *FSEIDFields {
	f := &FSEIDFields{
		SEID:        seid,
		IPv4Address: v4,
		IPv6Address: v6,
	}

	if v4 != nil {
		f.SetIPv4Flag()
	}

	if v6 != nil {
		f.SetIPv6Flag()
	}

	return f
}

// HasIPv4 reports whether IPv4 flag is set.
func (f *FSEIDFields) HasIPv4() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetIPv4Flag sets IPv4 flag in FSEID.
func (f *FSEIDFields) SetIPv4Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasIPv6 reports whether IPv6 flag is set.
func (f *FSEIDFields) HasIPv6() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetIPv6Flag sets IPv6 flag in FSEID.
func (f *FSEIDFields) SetIPv6Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseFSEIDFields parses b into FSEIDFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseFSEIDFields(b []byte) (*FSEIDFields, error) {
	f := &FSEIDFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *FSEIDFields) UnmarshalBinary(b []byte) error {
	return f.unmarshalBorrowed(bytes.Clone(b))
}

func (f *FSEIDFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp FSEIDFields

	l := len(b)
	if l < 9 {
		return io.ErrUnexpectedEOF
	}

	// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.37: ignore spare bits.
	tmp.Flags = b[0] & 3
	if tmp.Flags&3 == 0 {
		return ErrInvalidValue
	}
	offset := 1

	tmp.SEID = binary.BigEndian.Uint64(b[offset : offset+8])
	offset += 8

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

// Marshal returns the serialized bytes of FSEIDFields.
func (f *FSEIDFields) Marshal() ([]byte, error) {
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
func (f *FSEIDFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	// TS 29.244 V20.2.0 clause 8.2.37: at least one address is required,
	// and each presence flag selects an address of exactly that family.
	if f.Flags&^uint8(3) != 0 || f.Flags&3 == 0 ||
		f.HasIPv4() && f.IPv4Address.To4() == nil ||
		f.HasIPv6() && (f.IPv6Address.To16() == nil || f.IPv6Address.To4() != nil) ||
		!f.HasIPv4() && f.IPv4Address != nil || !f.HasIPv6() && f.IPv6Address != nil {
		return ErrInvalidValue
	}
	if f.MarshalLen() > 65535 {
		return ErrInvalidLength
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}

	l := len(b)
	if l < 9 {
		return io.ErrShortBuffer
	}

	b[0] = f.Flags
	offset := 1

	binary.BigEndian.PutUint64(b[offset:offset+8], f.SEID)
	offset += 8

	if f.HasIPv4() && f.IPv4Address != nil {
		if l < offset+4 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+4], f.IPv4Address.To4())
		offset += 4
	}

	if f.HasIPv6() && f.IPv6Address != nil {
		if l < offset+16 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+16], f.IPv6Address.To16())
	}

	return nil
}

// MarshalLen returns field length in integer.
func (f *FSEIDFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 9

	if f.HasIPv4() {
		l += 4
	}

	if f.HasIPv6() {
		l += 16
	}

	return l
}
