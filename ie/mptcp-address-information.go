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

// MPTCP Proxy Type definitions(TS24.193).
const (
	// MPTCPProxyTransportConverter selects Transport Converter.
	MPTCPProxyTransportConverter uint8 = 1
)

// NewMPTCPAddressInformation creates a new MPTCPAddressInformation IE.
func NewMPTCPAddressInformation(ptype uint8, port uint16, v4, v6 net.IP) *IE {
	fields := NewMPTCPAddressInformationFields(ptype, port, v4, v6)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(MPTCPAddressInformation, err)
	}

	return New(MPTCPAddressInformation, b)
}

// MPTCPAddressInformation returns MPTCPAddressInformation in structured format if the type of IE matches.
func (i *IE) MPTCPAddressInformation() (*MPTCPAddressInformationFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case MPTCPAddressInformation:
		fields, err := ParseMPTCPAddressInformationFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// MPTCPAddressInformationFields represents a fields contained in MPTCPAddressInformation IE.
type MPTCPAddressInformationFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// MPTCPProxyType is the mptcp proxy type.
	MPTCPProxyType uint8
	// MPTCPProxyPort is the mptcp proxy port.
	MPTCPProxyPort uint16
	// MPTCPIPv4Address is the mptcpIPv4 address.
	MPTCPIPv4Address net.IP
	// MPTCPIPv6Address is the mptcpIPv6 address.
	MPTCPIPv6Address net.IP
}

// NewMPTCPAddressInformationFields creates a new NewMPTCPAddressInformationFields.
func NewMPTCPAddressInformationFields(ptype uint8, port uint16, v4, v6 net.IP) *MPTCPAddressInformationFields {
	f := &MPTCPAddressInformationFields{
		Flags:          0x00,
		MPTCPProxyType: ptype,
		MPTCPProxyPort: port,
	}

	if v4 != nil {
		f.SetIPv4Flag()
		f.MPTCPIPv4Address = v4
	}
	if v6 != nil {
		f.SetIPv6Flag()
		f.MPTCPIPv6Address = v6
	}

	return f
}

// HasIPv6 reports whether IPv6 flag is set.
func (f *MPTCPAddressInformationFields) HasIPv6() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetIPv6Flag sets IPv6 flag in MPTCPAddressInformation.
func (f *MPTCPAddressInformationFields) SetIPv6Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasIPv4 reports whether IPv4 flag is set.
func (f *MPTCPAddressInformationFields) HasIPv4() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetIPv4Flag sets IPv4 flag in MPTCPAddressInformation.
func (f *MPTCPAddressInformationFields) SetIPv4Flag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseMPTCPAddressInformationFields parses b into MPTCPAddressInformationFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseMPTCPAddressInformationFields(b []byte) (*MPTCPAddressInformationFields, error) {
	f := &MPTCPAddressInformationFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *MPTCPAddressInformationFields) UnmarshalBinary(b []byte) error {
	return f.unmarshalBorrowed(bytes.Clone(b))
}

func (f *MPTCPAddressInformationFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp MPTCPAddressInformationFields

	l := len(b)
	if l < 4 {
		return io.ErrUnexpectedEOF
	}

	// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.157: ignore spare bits.
	tmp.Flags = b[0] & 3
	tmp.MPTCPProxyType = b[1]
	tmp.MPTCPProxyPort = binary.BigEndian.Uint16(b[2:4])
	offset := 4

	if tmp.HasIPv4() {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		tmp.MPTCPIPv4Address = net.IP(b[offset : offset+4 : offset+4])
		offset += 4
	}

	if tmp.HasIPv6() {
		if l < offset+16 {
			return io.ErrUnexpectedEOF
		}
		tmp.MPTCPIPv6Address = net.IP(b[offset : offset+16 : offset+16])
	}

	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of MPTCPAddressInformationFields.
func (f *MPTCPAddressInformationFields) Marshal() ([]byte, error) {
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
func (f *MPTCPAddressInformationFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	// TS 29.244 V20.2.0 clause 8.2.157: validate address presence and family.
	if f.Flags&^uint8(3) != 0 || !ipv4FieldValid(f.MPTCPIPv4Address, f.HasIPv4()) || !ipv6FieldValid(f.MPTCPIPv6Address, f.HasIPv6()) {
		return ErrInvalidValue
	}
	if f.MarshalLen() > 65535 {
		return ErrInvalidLength
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}

	l := len(b)
	if l < 4 {
		return io.ErrShortBuffer
	}

	b[0] = f.Flags
	b[1] = f.MPTCPProxyType
	binary.BigEndian.PutUint16(b[2:4], f.MPTCPProxyPort)
	offset := 4

	if f.HasIPv4() {
		if l < offset+4 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+4], f.MPTCPIPv4Address.To4())
		offset += 4
	}

	if f.HasIPv6() {
		if l < offset+16 {
			return io.ErrShortBuffer
		}
		copy(b[offset:offset+16], f.MPTCPIPv6Address.To16())
	}

	return nil
}

// MarshalLen returns field length in integer.
func (f *MPTCPAddressInformationFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 1 + 1 + 2
	if f.HasIPv4() {
		l += 4
	}
	if f.HasIPv6() {
		l += 16
	}

	return l
}
