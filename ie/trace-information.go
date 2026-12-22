// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"fmt"
	"io"
	"net/netip"

	identity "github.com/gomaja/go-3gpp-identity"
)

// NewTraceInformation creates a Trace Information IE for a trace collection entity.
func NewTraceInformation(plmn identity.PLMN, id [3]byte, events []byte, depth uint8, interfaces []byte, ip netip.Addr) *IE {
	b, err := NewTraceInformationFields(plmn, id, events, depth, interfaces, ip).Marshal()
	if err != nil {
		return newInvalidFieldsIE(TraceInformation, err)
	}
	return New(TraceInformation, b)
}

// TraceInformation returns the decoded Trace Information fields.
func (i *IE) TraceInformation() (*TraceInformationFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}
	if i.Type != TraceInformation {
		return nil, &InvalidTypeError{Type: i.Type}
	}
	if i.err != nil {
		return nil, i.err
	}
	return ParseTraceInformationFields(i.Payload)
}

// TraceInformationFields represents TS 29.244 V20.2.0 clause 8.2.108.
type TraceInformationFields struct {
	// PLMN identifies the network that allocated the trace ID.
	PLMN identity.PLMN
	// TraceID holds the three trace identifier octets.
	TraceID [3]byte
	// TriggeringEvents identifies the events that trigger tracing.
	TriggeringEvents []byte
	// SessionTraceDepth specifies the level of trace detail.
	SessionTraceDepth uint8
	// ListOfInterfaces selects the interfaces to trace.
	ListOfInterfaces []byte
	// IPAddressOfTraceCollectionEntity identifies the trace collector.
	IPAddressOfTraceCollectionEntity netip.Addr
}

// NewTraceInformationFields creates trace fields retaining events and interfaces.
func NewTraceInformationFields(plmn identity.PLMN, id [3]byte, events []byte, depth uint8, interfaces []byte, ip netip.Addr) *TraceInformationFields {
	return &TraceInformationFields{
		PLMN:                             plmn,
		TraceID:                          id,
		TriggeringEvents:                 events,
		SessionTraceDepth:                depth,
		ListOfInterfaces:                 interfaces,
		IPAddressOfTraceCollectionEntity: ip,
	}
}

// ParseTraceInformationFields parses b into TraceInformationFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseTraceInformationFields(b []byte) (*TraceInformationFields, error) {
	f := &TraceInformationFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the trace fields on success.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *TraceInformationFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if len(b) < 6 {
		return io.ErrUnexpectedEOF
	}
	plmn, err := identity.DecodePLMN(b[:3])
	if err != nil {
		return fmt.Errorf("%w: trace PLMN: %w", ErrInvalidValue, err)
	}
	offset := 6
	events, err := takeLength8(b, &offset)
	if err != nil {
		return err
	}
	if offset == len(b) {
		return io.ErrUnexpectedEOF
	}
	depth := b[offset]
	offset++
	interfaces, err := takeLength8(b, &offset)
	if err != nil {
		return err
	}
	if offset == len(b) {
		return io.ErrUnexpectedEOF
	}
	if b[offset] != 4 && b[offset] != 16 {
		return ErrInvalidLength
	}
	address, err := takeLength8(b, &offset)
	if err != nil {
		return err
	}
	ip, ok := netip.AddrFromSlice(address)
	if !ok {
		return ErrInvalidLength
	}
	*f = TraceInformationFields{
		PLMN:                             plmn,
		TraceID:                          [3]byte(b[3:6]),
		TriggeringEvents:                 append([]byte(nil), events...),
		SessionTraceDepth:                depth,
		ListOfInterfaces:                 append([]byte(nil), interfaces...),
		IPAddressOfTraceCollectionEntity: ip,
	}
	return nil
}

func (f *TraceInformationFields) validate() error {
	if f == nil {
		return ErrIENotFound
	}
	if len(f.TriggeringEvents) > 255 || len(f.ListOfInterfaces) > 255 {
		return ErrInvalidLength
	}
	ip := f.IPAddressOfTraceCollectionEntity
	if !addedAddressValid(ip, ip.BitLen(), true) {
		return ErrInvalidValue
	}
	if _, err := identity.NewPLMN(f.PLMN.MCC, f.PLMN.MNC); err != nil {
		return fmt.Errorf("%w: trace PLMN: %w", ErrInvalidValue, err)
	}
	return nil
}

// Marshal encodes the trace fields.
func (f *TraceInformationFields) Marshal() ([]byte, error) {
	if err := f.validate(); err != nil {
		return nil, err
	}
	b := make([]byte, f.MarshalLen())
	f.writeTo(b)
	return b, nil
}

// MarshalTo writes the trace fields to b, deriving the three lengths.
func (f *TraceInformationFields) MarshalTo(b []byte) error {
	if err := f.validate(); err != nil {
		return err
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}
	f.writeTo(b)
	return nil
}

func (f *TraceInformationFields) writeTo(b []byte) {
	plmn := f.PLMN.Bytes()
	copy(b[:3], plmn[:])
	copy(b[3:6], f.TraceID[:])
	b[6] = byte(len(f.TriggeringEvents))
	offset := 7 + copy(b[7:], f.TriggeringEvents)
	b[offset] = f.SessionTraceDepth
	b[offset+1] = byte(len(f.ListOfInterfaces))
	offset += 2 + copy(b[offset+2:], f.ListOfInterfaces)
	ip := f.IPAddressOfTraceCollectionEntity
	b[offset] = byte(ip.BitLen() / 8)
	copy(b[offset+1:], ip.AsSlice())
}

// MarshalLen returns the encoded size including all three length octets.
func (f *TraceInformationFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return 10 + len(f.TriggeringEvents) + len(f.ListOfInterfaces) + f.IPAddressOfTraceCollectionEntity.BitLen()/8
}
