// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"encoding/binary"
	"io"
	"net"
)

// NewOuterHeaderCreation creates a new OuterHeaderCreation IE.
func NewOuterHeaderCreation(desc uint16, teid uint32, v4, v6 string, port uint16, ctag, stag uint32) *IE {
	fields := NewOuterHeaderCreationFields(desc, teid, v4, v6, port, ctag, stag)
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(OuterHeaderCreation, err)
	}

	return New(OuterHeaderCreation, b)
}

// OuterHeaderCreation returns OuterHeaderCreation in *OuterHeaderCreationFields if the type of IE matches.
func (i *IE) OuterHeaderCreation() (*OuterHeaderCreationFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case OuterHeaderCreation:
		f, err := ParseOuterHeaderCreationFields(i.Payload)
		if err != nil {
			return nil, err
		}
		return f, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// HasTEID reports whether an IE has TEID bit.
func (i *IE) HasTEID() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.HasTEID()
}

// HasPortNumber reports whether an IE has Port Number bit.
func (i *IE) HasPortNumber() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.HasPortNumber()
}

// HasIPv4 reports whether an IE has IPv4 bit.
func (i *IE) HasIPv4() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case OuterHeaderCreation:
		if len(i.Payload) < 1 {
			return false
		}
		v, err := i.OuterHeaderCreation()
		if err != nil {
			return false
		}

		return v.HasIPv4()
	case UEIPAddress:
		if len(i.Payload) < 1 {
			return false
		}

		return has2ndBit(i.Payload[0]) && !has5thBit(i.Payload[0])
	case FSEID:
		v, err := i.FSEID()
		if err != nil {
			return false
		}
		return v.HasIPv4()
	case FTEID:
		v, err := i.FTEID()
		if err != nil {
			return false
		}
		return v.HasIPv4()
	case IPVersion:
		// TS 29.244 V20.2.0 clause 8.2.177: V4 bit 1, V6 bit 2.
		v, err := i.IPVersion()
		if err != nil {
			return false
		}
		return has1stBit(v)
	default:
		return false
	}
}

// HasIPv6 reports whether an IE has IPv6 bit.
func (i *IE) HasIPv6() bool {
	if i == nil {
		return false
	}

	switch i.Type {
	case OuterHeaderCreation:
		if len(i.Payload) < 1 {
			return false
		}
		v, err := i.OuterHeaderCreation()
		if err != nil {
			return false
		}

		return v.HasIPv6()
	case UEIPAddress:
		if len(i.Payload) < 1 {
			return false
		}

		// TS 29.244 V20.2.0 clause 8.2.62: CHV6, not CHV4, suppresses IPv6.
		return has1stBit(i.Payload[0]) && !has6thBit(i.Payload[0])
	case FSEID:
		v, err := i.FSEID()
		if err != nil {
			return false
		}
		return v.HasIPv6()
	case FTEID:
		v, err := i.FTEID()
		if err != nil {
			return false
		}
		return v.HasIPv6()
	case IPVersion:
		// TS 29.244 V20.2.0 clause 8.2.177: V4 bit 1, V6 bit 2.
		v, err := i.IPVersion()
		if err != nil {
			return false
		}
		return has2ndBit(v)
	default:
		return false
	}
}

// HasCTag reports whether an IE has CTAG bit.
func (i *IE) HasCTag() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.HasCTag()
}

// HasSTag reports whether an IE has STAG bit.
func (i *IE) HasSTag() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.HasSTag()
}

// IsN19 reports whether an IE has N19 bit.
func (i *IE) IsN19() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 2 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.IsN19()
}

// IsN6 reports whether an IE has N6 bit.
func (i *IE) IsN6() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 2 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.IsN6()
}

// IsLLSSMCTEID reports whether an IE has Low Layer SSM and C-TEID bit.
func (i *IE) IsLLSSMCTEID() bool {
	if i == nil {
		return false
	}

	if i.Type != OuterHeaderCreation {
		return false
	}
	if len(i.Payload) < 2 {
		return false
	}
	v, err := i.OuterHeaderCreation()
	if err != nil {
		return false
	}

	return v.IsLLSSMCTEID()
}

// OuterHeaderCreationFields represents a fields contained in OuterHeaderCreation IE.
type OuterHeaderCreationFields struct {
	// OuterHeaderCreationDescription is the outer header creation description.
	OuterHeaderCreationDescription uint16
	// TEID is the tunnel endpoint identifier.
	TEID uint32
	// IPv4Address is the IPv4 address, when present.
	IPv4Address net.IP
	// IPv6Address is the IPv6 address, when present.
	IPv6Address net.IP
	// PortNumber is the port number.
	PortNumber uint16
	// CTag is the c tag.
	CTag uint32
	// STag is the s tag.
	STag uint32
}

// NewOuterHeaderCreationFields creates a new OuterHeaderCreationFields.
func NewOuterHeaderCreationFields(desc uint16, teid uint32, v4, v6 string, port uint16, ctag, stag uint32) *OuterHeaderCreationFields {
	f := &OuterHeaderCreationFields{
		OuterHeaderCreationDescription: desc, TEID: teid,
		IPv4Address: parseIPArgument(v4), IPv6Address: parseIPArgument(v6),
		PortNumber: port, CTag: ctag, STag: stag,
	}

	return f
}

// ParseOuterHeaderCreationFields parses b into OuterHeaderCreationFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseOuterHeaderCreationFields(b []byte) (*OuterHeaderCreationFields, error) {
	f := &OuterHeaderCreationFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *OuterHeaderCreationFields) UnmarshalBinary(b []byte) error {
	if err := f.unmarshalBorrowed(b); err != nil {
		return err
	}
	f.IPv4Address, f.IPv6Address = ownAddresses(f.IPv4Address, f.IPv6Address)
	return nil
}

func (f *OuterHeaderCreationFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp OuterHeaderCreationFields

	l := len(b)
	if l < 2 {
		return io.ErrUnexpectedEOF
	}

	// TS 29.244 V20.2.0 Table 8.2.56-1: octet 6 bits 4-8 are spare.
	tmp.OuterHeaderCreationDescription = binary.BigEndian.Uint16(b[0:2]) & 0xff07
	if !tmp.validDescription() {
		return ErrInvalidValue
	}
	offset := 2

	// TS 29.244 V20.2.0 Table 8.2.56-1: tags use bits 5/7 and 5/8.
	oct5 := b[0]
	if has1stBit(oct5) || has2ndBit(oct5) {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		tmp.TEID = binary.BigEndian.Uint32(b[offset : offset+4])
		offset += 4
	}

	if has1stBit(oct5) || has3rdBit(oct5) || has5thBit(oct5) {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv4Address = net.IP(b[offset : offset+4 : offset+4]).To4()
		offset += 4
	}

	if has2ndBit(oct5) || has4thBit(oct5) || has6thBit(oct5) {
		if l < offset+16 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv6Address = net.IP(b[offset : offset+16 : offset+16]).To16()
		offset += 16
	}

	if has3rdBit(oct5) || has4thBit(oct5) {
		if l < offset+2 {
			return io.ErrUnexpectedEOF
		}
		tmp.PortNumber = binary.BigEndian.Uint16(b[offset : offset+2])
		offset += 2
	}

	// TS 29.244 §§8.2.56, 8.2.94 and 8.2.95. Decode the embedded
	// tags like standalone values, ignoring spare and unselected fields.
	for _, tag := range [...]struct {
		selected bool
		value    *uint32
	}{{tmp.HasCTag(), &tmp.CTag}, {tmp.HasSTag(), &tmp.STag}} {
		if !tag.selected {
			continue
		}
		v, err := decodeVLANTag(b[offset:])
		if err != nil {
			return err
		}
		octets := vlanTagOctets(v)
		*tag.value = uint32(octets[0])<<16 | uint32(octets[1])<<8 | uint32(octets[2])
		offset += 3
	}

	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of OuterHeaderCreationFields.
func (f *OuterHeaderCreationFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// TS 29.244 V20.2.0 Table 8.2.56-1, Note 7. The Low Layer SSM and
// C-TEID flag precludes explicit TEID, address and port fields.
func (f *OuterHeaderCreationFields) validDescription() bool {
	desc := f.OuterHeaderCreationDescription
	if f.IsLLSSMCTEID() && (f.HasTEID() || f.HasIPv4() || f.HasIPv6() || f.HasPortNumber()) {
		return false
	}
	return desc != 0 && desc&^0xff07 == 0
}

// MarshalTo writes the encoded fields to b.
func (f *OuterHeaderCreationFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	// TS 29.244 V20.2.0 clause 8.2.56: at least one description bit is
	// required for a non-null value.
	if !f.validDescription() {
		return ErrInvalidValue
	}
	// Validate address presence and family.
	if !f.HasTEID() && f.TEID != 0 || !f.HasPortNumber() && f.PortNumber != 0 ||
		!f.HasCTag() && f.CTag != 0 || !f.HasSTag() && f.STag != 0 || f.CTag > 0xffffff || f.STag > 0xffffff ||
		!ipv4FieldValid(f.IPv4Address, f.HasIPv4()) || !ipv6FieldValid(f.IPv6Address, f.HasIPv6()) {
		return ErrInvalidValue
	}
	var ctag, stag []byte
	if f.HasCTag() {
		ctag = []byte{byte(f.CTag >> 16), byte(f.CTag >> 8), byte(f.CTag)}
	}
	if f.HasSTag() {
		stag = []byte{byte(f.STag >> 16), byte(f.STag >> 8), byte(f.STag)}
	}
	if err := validateEmbeddedTags(ctag, stag, true); err != nil {
		return err
	}
	if f.MarshalLen() > 65535 {
		return ErrInvalidLength
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}

	l := len(b)
	if l < 2 {
		return io.ErrShortBuffer
	}

	binary.BigEndian.PutUint16(b[0:2], f.OuterHeaderCreationDescription)
	offset := 2

	oct5 := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)

	if has1stBit(oct5) || has2ndBit(oct5) {
		binary.BigEndian.PutUint32(b[offset:offset+4], f.TEID)
		offset += 4
	}

	if has1stBit(oct5) || has3rdBit(oct5) || has5thBit(oct5) {
		if f.IPv4Address.To4() == nil {
			return ErrMalformed
		}
		copy(b[offset:offset+4], f.IPv4Address.To4())
		offset += 4
	}

	if has2ndBit(oct5) || has4thBit(oct5) || has6thBit(oct5) {
		if f.IPv6Address.To16() == nil {
			return ErrMalformed
		}
		copy(b[offset:offset+16], f.IPv6Address.To16())
		offset += 16
	}

	if has3rdBit(oct5) || has4thBit(oct5) {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.PortNumber)
		offset += 2
	}

	if has7thBit(oct5) {
		copy(b[offset:offset+3], ctag)
		offset += 3
	}

	if has8thBit(oct5) {
		copy(b[offset:offset+3], stag)
	}

	return nil
}

// MarshalLen returns field length in integer.
func (f *OuterHeaderCreationFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 2

	if f.HasTEID() {
		l += 4
	}
	if f.HasIPv4() {
		l += 4
	}
	if f.HasIPv6() {
		l += 16
	}
	if f.HasPortNumber() {
		l += 2
	}
	if f.HasCTag() {
		l += 3
	}
	if f.HasSTag() {
		l += 3
	}

	return l
}

// HasTEID reports whether TEID field is set.
func (f *OuterHeaderCreationFields) HasTEID() bool {
	if f == nil {
		return false
	}

	// The TEID field shall be present
	// if the Outer Header Creation Description requests
	// the creation of aGTP-U header. Otherwise it shall not be present.
	desc := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)
	return has1stBit(desc) || has2ndBit(desc)
}

// HasIPv4 reports whether IPv4 Address field is set.
func (f *OuterHeaderCreationFields) HasIPv4() bool {
	if f == nil {
		return false
	}

	// The IPv4 Address field shall be present
	// if the Outer Header Creation Description requests
	// the creation of an IPv4 header. Otherwise it shall not be present.
	desc := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)
	return has1stBit(desc) || has3rdBit(desc) || has5thBit(desc)
}

// HasIPv6 reports whether IPv6 Address field is set.
func (f *OuterHeaderCreationFields) HasIPv6() bool {
	if f == nil {
		return false
	}

	// The IPv6 Address field shall be present
	// if the Outer Header Creation Description requests
	// the creation of an IPv6 header. Otherwise it shall not be present.
	desc := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)
	return has2ndBit(desc) || has4thBit(desc) || has6thBit(desc)
}

// HasPortNumber reports whether Port Number field is set.
func (f *OuterHeaderCreationFields) HasPortNumber() bool {
	if f == nil {
		return false
	}

	// The Port Number field shall be present
	// if the Outer Header Creation Description requests
	// the creation of a UDP/IP header. Otherwise it shall not be present.
	desc := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)
	return has3rdBit(desc) || has4thBit(desc)
}

// HasCTag reports whether C-TAG field is set.
func (f *OuterHeaderCreationFields) HasCTag() bool {
	if f == nil {
		return false
	}

	// The C-TAG field shall be present
	// if the Outer Header Creation Description requests
	// the setting of the C-Tag in Ethernet packet. Otherwise it shall not be present.
	desc := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)
	return has7thBit(desc)
}

// HasSTag reports whether S-TAG field is set.
func (f *OuterHeaderCreationFields) HasSTag() bool {
	if f == nil {
		return false
	}

	// The S-TAG field shall be present
	// if the Outer Header Creation Description requests
	// the setting of the S-Tag in Ethernet packet. Otherwise it shall not be present.
	desc := uint8((f.OuterHeaderCreationDescription & 0xff00) >> 8)
	return has8thBit(desc)
}

// IsN19 reports whether Outer Header Creation Description has N19 Indication.
func (f *OuterHeaderCreationFields) IsN19() bool {
	if f == nil {
		return false
	}

	desc := uint8(f.OuterHeaderCreationDescription & 0x00FF)
	return has1stBit(desc)
}

// IsN6 reports whether the description has the N6 indication (Table 8.2.56-1).
func (f *OuterHeaderCreationFields) IsN6() bool {
	if f == nil {
		return false
	}

	desc := uint8(f.OuterHeaderCreationDescription & 0x00FF)
	return has2ndBit(desc)
}

// IsLLSSMCTEID reports whether Outer Header Creation Description has Low Layer SSM and C-TEID
// This bit has been introduced in release 17.2
func (f *OuterHeaderCreationFields) IsLLSSMCTEID() bool {
	if f == nil {
		return false
	}

	desc := uint8(f.OuterHeaderCreationDescription & 0x00FF)
	return has3rdBit(desc)
}
