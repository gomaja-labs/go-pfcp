// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"time"
)

// NewRemoteGTPUPeer creates a new RemoteGTPUPeer IE.
func NewRemoteGTPUPeer(flags uint8, v4, v6 string, di uint8, ni string, recoveryTimestamp time.Time) *IE {
	fields := NewRemoteGTPUPeerFields(flags, v4, v6, di, ni, recoveryTimestamp)
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(RemoteGTPUPeer, err)
	}

	return New(RemoteGTPUPeer, b)
}

// RemoteGTPUPeer returns RemoteGTPUPeer in *RemoteGTPUPeerFields if the type of IE matches.
func (i *IE) RemoteGTPUPeer() (*RemoteGTPUPeerFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case RemoteGTPUPeer:
		fields, err := ParseRemoteGTPUPeerFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// HasNI reports whether an IE has NI bit.
func (i *IE) HasNI() bool {
	if i == nil {
		return false
	}

	if i.Type != RemoteGTPUPeer {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has4thBit(i.Payload[0])
}

// HasDI reports whether an IE has DI bit.
func (i *IE) HasDI() bool {
	if i == nil {
		return false
	}

	if i.Type != RemoteGTPUPeer {
		return false
	}
	if len(i.Payload) < 1 {
		return false
	}

	return has3rdBit(i.Payload[0])
}

// RemoteGTPUPeerFields represents a fields contained in RemoteGTPUPeer IE.
type RemoteGTPUPeerFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// IPv4Address is the IPv4 address, when present.
	IPv4Address net.IP
	// IPv6Address is the IPv6 address, when present.
	IPv6Address net.IP
	// DILength is the encoded destination interface length in octets.
	DILength uint16
	// DestinationInterface is the destination interface.
	DestinationInterface uint8
	// NILength is the encoded network instance length in octets.
	NILength uint16
	// NetworkInstance is the unchanged octet string (TS 29.244 V20.2.0 clauses
	// 8.2.70 and 8.2.4); no character set is imposed or checked.
	NetworkInstance string
	// RecoveryTimestamp is the recovery timestamp of the peer GTP-U entity.
	RecoveryTimestamp time.Time
	invalidArgument   bool
}

// NewRemoteGTPUPeerFields creates a new RemoteGTPUPeerFields.
func NewRemoteGTPUPeerFields(flags uint8, v4, v6 string, di uint8, ni string, recoveryTimestamp time.Time) *RemoteGTPUPeerFields {
	f := &RemoteGTPUPeerFields{Flags: flags, RecoveryTimestamp: recoveryTimestamp}

	f.IPv4Address = parseIPArgument(v4)
	f.IPv6Address = parseIPArgument(v6)
	f.invalidArgument = v4 != "" && f.IPv4Address == nil || v6 != "" && f.IPv6Address == nil

	f.DestinationInterface = di
	if flags&4 != 0 {
		f.DILength = 1
	}
	f.NetworkInstance = ni
	f.NILength = uint16(len(ni))

	return f
}

// ParseRemoteGTPUPeerFields parses b into RemoteGTPUPeerFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseRemoteGTPUPeerFields(b []byte) (*RemoteGTPUPeerFields, error) {
	f := &RemoteGTPUPeerFields{}
	if err := f.unmarshalBorrowed(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *RemoteGTPUPeerFields) UnmarshalBinary(b []byte) error {
	return f.unmarshalBorrowed(bytes.Clone(b))
}

func (f *RemoteGTPUPeerFields) unmarshalBorrowed(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp RemoteGTPUPeerFields

	l := len(b)
	if l < 1 {
		return io.ErrUnexpectedEOF
	}

	tmp.Flags = b[0] & 0x1f
	if tmp.Flags&3 == 0 {
		return ErrInvalidValue
	}
	offset := 1

	if has2ndBit(tmp.Flags) {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv4Address = net.IP(b[offset : offset+4 : offset+4]).To4()
		offset += 4
	}

	if has1stBit(tmp.Flags) {
		if l < offset+16 {
			return io.ErrUnexpectedEOF
		}
		tmp.IPv6Address = net.IP(b[offset : offset+16 : offset+16]).To16()
		offset += 16
	}

	if has3rdBit(tmp.Flags) {
		if l < offset+2 {
			return io.ErrUnexpectedEOF
		}
		tmp.DILength = binary.BigEndian.Uint16(b[offset : offset+2])
		offset += 2

		if l < offset+int(tmp.DILength) {
			return io.ErrUnexpectedEOF
		}
		// TS 29.244 V20.2.0 clauses 8.2.70 and 8.2.24: the first
		// Destination Interface octet is mandatory; extension octets may follow.
		if tmp.DILength == 0 {
			return ErrInvalidLength
		}
		tmp.DestinationInterface = b[offset] & 0x0f
		offset += int(tmp.DILength)
	}

	if has4thBit(tmp.Flags) {
		if l < offset+2 {
			return io.ErrUnexpectedEOF
		}
		tmp.NILength = binary.BigEndian.Uint16(b[offset : offset+2])
		offset += 2

		if l < offset+int(tmp.NILength) {
			return io.ErrUnexpectedEOF
		}
		tmp.NetworkInstance = string(b[offset : offset+int(tmp.NILength)])
		offset += int(tmp.NILength)
	}

	// TS 29.244 V20.2.0 clause 8.2.70 references the timestamp in 8.2.114.
	if tmp.Flags&0x10 != 0 {
		if l < offset+4 {
			return io.ErrUnexpectedEOF
		}
		v, e := New(RecoveryTimeStamp, b[offset:offset+4]).valueAs3GPPTimestamp()
		if e != nil {
			return e
		}
		tmp.RecoveryTimestamp = v
	}
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of RemoteGTPUPeerFields.
func (f *RemoteGTPUPeerFields) Marshal() ([]byte, error) {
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
func (f *RemoteGTPUPeerFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if f.invalidArgument || f.Flags&3 == 0 || f.Flags&^uint8(31) != 0 || f.Flags&2 == 0 && len(f.IPv4Address) != 0 || f.Flags&1 == 0 && len(f.IPv6Address) != 0 || f.Flags&4 == 0 && (f.DILength != 0 || f.DestinationInterface != 0) || f.Flags&8 == 0 && (f.NILength != 0 || len(f.NetworkInstance) != 0) || f.Flags&16 == 0 && !f.RecoveryTimestamp.IsZero() || f.DestinationInterface > 15 {
		return ErrInvalidValue
	}
	// TS 29.244 V20.2.0 clause 8.2.70: validate address presence and family.
	if !ipv4FieldValid(f.IPv4Address, has2ndBit(f.Flags)) || !ipv6FieldValid(f.IPv6Address, has1stBit(f.Flags)) {
		return ErrInvalidValue
	}
	if f.MarshalLen() > 65535 {
		return ErrInvalidLength
	}
	if has3rdBit(f.Flags) && f.DILength == 0 {
		return ErrInvalidLength
	}
	if has4thBit(f.Flags) && len(f.NetworkInstance) != int(f.NILength) {
		return ErrInvalidLength
	}

	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}

	l := len(b)
	if l < 1 {
		return io.ErrShortBuffer
	}

	// TS 29.244 V20.2.0 §§8.2.70, 8.2.114 carry only the NTP seconds.
	var timestamp uint32
	if f.Flags&0x10 != 0 {
		v, err := timestampSeconds(f.RecoveryTimestamp)
		if err != nil {
			return &EncodeError{Type: RecoveryTimeStamp, HasLocation: true, Err: err}
		}
		timestamp = v
	}

	b[0] = f.Flags & 0x1f
	offset := 1

	if has2ndBit(f.Flags) {
		if f.IPv4Address.To4() == nil {
			return ErrMalformed
		}
		copy(b[offset:offset+4], f.IPv4Address.To4())
		offset += 4
	}

	if has1stBit(f.Flags) {
		if f.IPv6Address.To16() == nil {
			return ErrMalformed
		}
		copy(b[offset:offset+16], f.IPv6Address.To16())
		offset += 16
	}

	if has3rdBit(f.Flags) {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.DILength)
		offset += 2
		// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.24: zero spare extension octets.
		clear(b[offset : offset+int(f.DILength)])
		b[offset] = f.DestinationInterface
		offset += int(f.DILength)
	}

	if has4thBit(f.Flags) {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.NILength)
		offset += 2
		copy(b[offset:offset+int(f.NILength)], f.NetworkInstance)
		offset += int(f.NILength)
	}

	if f.Flags&0x10 != 0 {
		binary.BigEndian.PutUint32(b[offset:offset+4], timestamp)
	}
	return nil
}

// MarshalLen returns field length in integer.
func (f *RemoteGTPUPeerFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 1
	if has2ndBit(f.Flags) {
		l += 4
	}
	if has1stBit(f.Flags) {
		l += 16
	}
	if has3rdBit(f.Flags) {
		l += 2 + int(f.DILength)
	}
	if has4thBit(f.Flags) {
		l += 2 + int(f.NILength)
	}

	if f.Flags&0x10 != 0 {
		l += 4
	}
	return l
}

// NewRemoteGTPUPeerFromFields encodes all current fields of RemoteGTPUPeer.
func NewRemoteGTPUPeerFromFields(fields *RemoteGTPUPeerFields) *IE {
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(RemoteGTPUPeer, err)
	}
	return New(RemoteGTPUPeer, b)
}

// Equal compares the complete peer fields, including invalid constructor state.
func (f *RemoteGTPUPeerFields) Equal(other *RemoteGTPUPeerFields) bool {
	if f == nil || other == nil {
		return f == other
	}
	return f.Flags == other.Flags && f.IPv4Address.Equal(other.IPv4Address) && f.IPv6Address.Equal(other.IPv6Address) && f.DILength == other.DILength && f.DestinationInterface == other.DestinationInterface && f.NILength == other.NILength && f.NetworkInstance == other.NetworkInstance && f.RecoveryTimestamp.Equal(other.RecoveryTimestamp) && f.invalidArgument == other.invalidArgument
}
