// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"
	"math/bits"
	"net"
	"slices"
)

// NewMACAddress creates a new MACAddress IE.
func NewMACAddress(src, dst, upperSrc, upperDst net.HardwareAddr) *IE {
	fields := NewMACAddressFields(src, dst, upperSrc, upperDst)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(MACAddress, err)
	}

	return New(MACAddress, b)
}

// MACAddress returns MACAddress in structured format if the type of IE matches.
func (i *IE) MACAddress() (*MACAddressFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case MACAddress:
		fields, err := ParseMACAddressFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// MACAddressFields represents a fields contained in MACAddress IE.
type MACAddressFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// SourceMACAddress is the source mac address.
	SourceMACAddress net.HardwareAddr
	// DestinationMACAddress is the destination mac address.
	DestinationMACAddress net.HardwareAddr
	// UpperSourceMACAddress is the upper source mac address.
	UpperSourceMACAddress net.HardwareAddr
	// UpperDestinationMACAddress is the upper destination mac address.
	UpperDestinationMACAddress net.HardwareAddr
}

// NewMACAddressFields creates a new NewMACAddressFields.
func NewMACAddressFields(src, dst, upperSrc, upperDst net.HardwareAddr) *MACAddressFields {
	f := &MACAddressFields{}

	if src != nil {
		f.SetSOURFlag()
		f.SourceMACAddress = src
	}

	if dst != nil {
		f.SetDESTFlag()
		f.DestinationMACAddress = dst
	}

	if upperSrc != nil {
		f.SetUSOUFlag()
		f.UpperSourceMACAddress = upperSrc
	}

	if upperDst != nil {
		f.SetUDESFlag()
		f.UpperDestinationMACAddress = upperDst
	}

	return f
}

// HasUDES reports whether UDES flag is set.
func (f *MACAddressFields) HasUDES() bool {
	if f == nil {
		return false
	}

	return has4thBit(f.Flags)
}

// SetUDESFlag sets UDES flag in MACAddress.
func (f *MACAddressFields) SetUDESFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x08
}

// HasUSOU reports whether USOU flag is set.
func (f *MACAddressFields) HasUSOU() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetUSOUFlag sets USOU flag in MACAddress.
func (f *MACAddressFields) SetUSOUFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasDEST reports whether DEST flag is set.
func (f *MACAddressFields) HasDEST() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetDESTFlag sets DEST flag in MACAddress.
func (f *MACAddressFields) SetDESTFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasSOUR reports whether SOUR flag is set.
func (f *MACAddressFields) HasSOUR() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetSOURFlag sets SOUR flag in MACAddress.
func (f *MACAddressFields) SetSOURFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseMACAddressFields parses b into MACAddressFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseMACAddressFields(b []byte) (*MACAddressFields, error) {
	f := &MACAddressFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// TS 29.244 V20.2.0 clause 8.2.93 pairs each upper bound with a lower address.
func (f *MACAddressFields) validFlags() bool {
	return f.Flags != 0 && f.Flags&^0x0f == 0 && (!f.HasUSOU() || f.HasSOUR()) && (!f.HasUDES() || f.HasDEST())
}

func (f *MACAddressFields) addresses() [4]*net.HardwareAddr {
	return [4]*net.HardwareAddr{&f.SourceMACAddress, &f.DestinationMACAddress, &f.UpperSourceMACAddress, &f.UpperDestinationMACAddress}
}

// UnmarshalBinary decodes the selected six-octet MAC addresses.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *MACAddressFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if len(b) == 0 {
		return io.ErrUnexpectedEOF
	}
	v := MACAddressFields{Flags: b[0] & 0x0f}
	if !v.validFlags() {
		return ErrInvalidValue
	}
	if len(b) < v.MarshalLen() {
		return io.ErrUnexpectedEOF
	}
	offset := 1
	for n, addr := range v.addresses() {
		if v.Flags&(1<<n) != 0 {
			*addr = slices.Clone(b[offset : offset+6])
			offset += 6
		}
	}
	*f = v
	return nil
}

// Marshal returns the serialized bytes of MACAddressFields.
func (f *MACAddressFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalTo writes the selected addresses in flag order.
func (f *MACAddressFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.validFlags() {
		return ErrInvalidValue
	}
	addresses := f.addresses()
	for n, addr := range addresses {
		want := 0
		if f.Flags&(1<<n) != 0 {
			want = 6
		}
		if len(*addr) != want {
			return ErrInvalidValue
		}
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}
	b[0] = f.Flags
	offset := 1
	for _, addr := range addresses {
		offset += copy(b[offset:], *addr)
	}
	return nil
}

// MarshalLen returns the size selected by the four address flags.
func (f *MACAddressFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return 1 + 6*bits.OnesCount8(f.Flags&0x0f)
}
