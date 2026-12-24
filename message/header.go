// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package message

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Errors returned for invalid PFCP header values or framing.
var (
	// ErrInvalidLength reports a message length inconsistent with the input or
	// encoding limit. Received complete headers are exposed by InvalidLengthError.
	// TS 29.244 V20.2.0 clause 7.6.3.
	ErrInvalidLength = errors.New("invalid PFCP message length")
	// ErrInvalidHeader reports invalid PFCP header flags or framing.
	ErrInvalidHeader = errors.New("invalid PFCP header")
	// ErrNilMessage reports a nil message or header.
	ErrNilMessage = errors.New("nil PFCP message or header")
	// ErrSequenceOverflow reports a sequence number above the 24-bit maximum.
	ErrSequenceOverflow = errors.New("PFCP sequence number exceeds 24 bits")
	// ErrInvalidPriority reports invalid session message priority settings.
	ErrInvalidPriority = errors.New("PFCP priority requires S=1, MP=1 and a value from 0 to 15")
	// ErrBundledMessage reports FO on a standalone parse; use ParseDatagram for bundles.
	ErrBundledMessage = errors.New("PFCP follow-on message: use ParseDatagram")
)

// UnsupportedVersionError carries the header needed to answer with a Version
// Not Supported Response. No version-specific IEs have been decoded.
// TS 29.244 V20.2.0 clause 7.6.2.
type UnsupportedVersionError struct {
	// Header contains only the available fields for decoding errors:
	// Flags (including Version) from octet 1, with spare bits cleared; Type
	// from octet 2 when present. Octets 3–4 carry length, which Header does
	// not retain. SEID is read only with S=1 and at least 12 input octets.
	// SequenceNumber is read only with at least 7 octets for S=0 or 15 for
	// S=1. These use version-1 offsets without validating future layouts or
	// the declared length. MessagePriority and Payload are never populated.
	// Unavailable fields remain zero; zero alone does not prove presence.
	// Encoding errors instead expose the caller-supplied header.
	Header *Header
}

// Error describes the unsupported PFCP version.
func (e *UnsupportedVersionError) Error() string {
	if e == nil || e.Header == nil {
		return "unsupported PFCP version"
	}
	return fmt.Sprintf("unsupported PFCP version %d", e.Header.Version())
}

// InvalidLengthError reports a received message whose Length field disagrees
// with the octets received, although its complete header was received. The
// message body is not decoded. errors.Is(err, ErrInvalidLength) reports true.
// If Header.IsRequest reports true, answer with Cause "Invalid Length"
// (ie.CauseInvalidLength) and the received SequenceNumber; a session response
// carries the peer's SEID, or 0 (clause 7.2.2.4.2). Discard an unknown message
// type (clause 7.6.4). For a response, stop retransmitting the outstanding
// request with the same sequence number and notify the application.
// TS 29.244 V20.2.0 clause 7.6.3.
type InvalidLengthError struct {
	// Header contains the received Flags with spare bits cleared, Type,
	// SequenceNumber, SEID when S=1, and MessagePriority when S=1 and MP=1.
	// Payload is always nil: a message of invalid length is not processed further.
	Header *Header
	// Length is the received Length field: octets after the first four.
	Length int
	// Received counts octets after the first four up to the end of the input;
	// for ParseDatagram, this is the end of the datagram.
	Received int
}

// Error describes the inconsistent received length, or ErrInvalidLength for nil.
func (e *InvalidLengthError) Error() string {
	if e == nil {
		return ErrInvalidLength.Error()
	}
	minimum := 4
	if e.Header.HasSEID() {
		minimum = 12
	}
	if e.Length < minimum {
		return fmt.Sprintf("%s: Length field %d does not cover the header", ErrInvalidLength, e.Length)
	}
	return fmt.Sprintf("%s: Length field %d but %d octets follow it", ErrInvalidLength, e.Length, e.Received)
}

// Unwrap returns ErrInvalidLength.
func (e *InvalidLengthError) Unwrap() error { return ErrInvalidLength }

// Header represents a PFCP header. The wire length is always derived from the
// encoded content. MessagePriority is a value from 0 to 15,
// meaningful only when S and MP are set. Payload is the framed message body.
type Header struct {
	// Flags contains Version, FO, MP and S wire bits; spare bits are ignored
	// on receive. Encoding clears FO and spare bits. The datagram encoders
	// write FO in bundled output. Direct field assignment does not update flags.
	Flags uint8
	// Type is the wire message type. Typed messages reject a type that differs
	// from their schema on encode.
	Type uint8
	// SEID is the wire session endpoint identifier when S is set; otherwise
	// encoding ignores it and the message's SEID() returns zero. SetSEID sets S.
	SEID uint64
	// SequenceNumber is the 24-bit transaction sequence; encoding rejects values above 0xffffff.
	SequenceNumber uint32
	// MessagePriority is the unshifted wire priority, 0..15, when S and MP
	// are set; otherwise encoding ignores it and MP() returns zero. SetMP
	// enables MP for a session header; ClearMP clears the flag and value.
	MessagePriority uint8
	// Payload is the framed body for Header encoding. In concrete messages
	// it supplies only the received IE ordering template; current IE fields
	// supply the encoded values.
	Payload []byte
}

// NewHeader creates a version 1 header. S is derived from the message type;
// node messages ignore seid. Unknown types default to session framing.
// TS 29.244 V20.2.0 clause 7.2.2.4.1 and Table 7.3-1.
func NewHeader(mtype uint8, seid uint64, seq uint32, payload []byte) *Header {
	h := &Header{Flags: 0x21, Type: mtype, SEID: seid, SequenceNumber: seq, Payload: payload}
	if isNodeType(mtype) {
		h.Flags = 0x20
		h.SEID = 0
	}
	return h
}

// IsRequest classifies the wire Type field using TS 29.244 V20.2.0 Table 7.3-1.
// It returns false for responses, unknown types and a nil header.
func (h *Header) IsRequest() bool { return h != nil && isRequestType(h.Type) }

// HasFO reports whether another message follows in the datagram.
func (h *Header) HasFO() bool { return h != nil && h.Flags&4 != 0 }

// HasMP reports whether the priority is present.
func (h *Header) HasMP() bool { return h != nil && h.Flags&2 != 0 }

// HasSEID reports whether the SEID field is present.
func (h *Header) HasSEID() bool { return h != nil && h.Flags&1 != 0 }

func (h *Header) validate() error { return h.validateFrame(h.MarshalLen(), true) }

func (h *Header) validateFrame(n int, received bool) error {
	if h == nil {
		return ErrNilMessage
	}
	if h.Version() != 1 {
		return &UnsupportedVersionError{Header: h}
	}
	return h.validateFrameFields(n, received)
}

// validateFrameFields checks a version-1 frame without retaining h.
func (h *Header) validateFrameFields(n int, received bool) error {
	if h.SequenceNumber > 0xffffff {
		return ErrSequenceOverflow
	}
	if isNodeType(h.Type) && h.HasSEID() || knownSessionType(h.Type) && !h.HasSEID() {
		return ErrInvalidHeader
	}
	if !h.HasSEID() && (received && h.HasFO() || h.HasMP()) {
		return ErrInvalidHeader
	}
	if h.HasMP() && h.MessagePriority > 15 {
		return ErrInvalidPriority
	}
	// TS 29.244 V20.2.0 §7.4.4.7 permits only the node header.
	// Check both a supplied payload and the size derived from message IEs.
	if h.Type == MsgTypeVersionNotSupportedResponse && (len(h.Payload) != 0 || n != 8) {
		return ErrInvalidLength
	}
	if n < h.headerLen() || n-4 > 0xffff {
		return ErrInvalidLength
	}
	return nil
}

// Marshal returns the complete header and payload encoding with FO cleared.
func (h *Header) Marshal() ([]byte, error) {
	n := h.MarshalLen()
	if err := h.validateFrame(n, false); err != nil {
		return nil, err
	}
	b := make([]byte, n)
	h.writeFramePayload(b)
	return b, nil
}

// MarshalTo encodes the header and payload, computing Message Length and zeroing
// spare bits. It returns io.ErrShortBuffer without writing if b is too short.
// The payload may overlap b.
// TS 29.244 clauses 7.2.2.1 through 7.2.2.4.1.
func (h *Header) MarshalTo(b []byte) error {
	n := h.MarshalLen()
	if err := h.validateFrame(n, false); err != nil {
		return err
	}
	if len(b) < n {
		return io.ErrShortBuffer
	}
	h.writeFramePayload(b[:n])
	return nil
}

func (h *Header) writeFramePayload(b []byte) {
	size := h.headerLen()
	// Move the payload before writing a header over its source.
	copy(b[size:], h.Payload)
	h.writeHeader(b[:size], len(b))
}

// writeHeader emits only the fixed fields, clearing FO and spare bits.
// TS 29.244 V20.2.0 clause 7.2.2.4.1.
func (h *Header) writeHeader(b []byte, n int) {
	b[0], b[1] = h.Flags&^0x1c, h.Type
	binary.BigEndian.PutUint16(b[2:4], uint16(n-4))
	offset := 4
	if h.HasSEID() {
		binary.BigEndian.PutUint64(b[offset:offset+8], h.SEID)
		offset += 8
	}
	copy(b[offset:offset+3], uint32To24(h.SequenceNumber))
	b[offset+3] = 0
	if h.HasSEID() && h.HasMP() {
		b[offset+3] = h.MessagePriority << 4
	}
}

// ParseHeader decodes exactly one framed message, including its payload. FO may
// be set; this low-level API does not validate the surrounding datagram.
// Unsupported versions return UnsupportedVersionError as soon as octet 1 exists.
// A complete header with inconsistent Length returns InvalidLengthError;
// an incomplete header returns io.ErrUnexpectedEOF (TS 29.244 V20.2.0 clause 7.6.3).
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseHeader(b []byte) (*Header, error) {
	return parseHeader(b, false)
}

// frameSize validates the advertised extent without reading beyond it.
// TS 29.244 V20.2.0 clause 7.2.2.4.1: Length excludes the first four octets.
func frameSize(b []byte) (int, error) {
	// TS 29.244 V20.2.0 clause 7.6.2: version takes precedence over framing.
	if len(b) > 0 && b[0]>>5 != 1 {
		h := &Header{Flags: b[0] &^ 0x18}
		if len(b) > 1 {
			h.Type = b[1]
		}
		offset := 4
		if h.HasSEID() {
			if len(b) >= 12 {
				h.SEID = binary.BigEndian.Uint64(b[4:12])
			}
			offset = 12
		}
		if len(b) >= offset+3 {
			h.SequenceNumber = uint24To32(b[offset : offset+3])
		}
		return 0, &UnsupportedVersionError{Header: h}
	}

	if len(b) < 4 {
		return 0, io.ErrUnexpectedEOF
	}
	minimum := 8
	if b[0]&1 != 0 {
		minimum = 16
	}
	// TS 29.244 V20.2.0 clause 7.6.3 distinguishes a short respective
	// header from an inconsistent Length field after a complete header.
	if len(b) < minimum {
		return 0, io.ErrUnexpectedEOF
	}
	length := int(binary.BigEndian.Uint16(b[2:4]))
	if length < minimum-4 {
		return 0, invalidLength(b)
	}
	n := length + 4
	if len(b) < n {
		return 0, invalidLength(b)
	}
	return n, nil
}

// decodeHeaderFields reads a complete version-1 header, without its payload.
// Callers must first check the respective header size (8 or 16 octets).
// TS 29.244 V20.2.0 clause 7.2.2.4.1.
func decodeHeaderFields(b []byte) Header {
	h := Header{Flags: b[0] &^ 0x18, Type: b[1]}
	offset := 4
	if h.HasSEID() {
		h.SEID = binary.BigEndian.Uint64(b[offset : offset+8])
		offset += 8
	}
	h.SequenceNumber = uint24To32(b[offset : offset+3])
	if h.HasSEID() && h.HasMP() {
		h.MessagePriority = b[offset+3] >> 4
	}
	return h
}

// invalidLength requires a complete header and never retains a message body.
func invalidLength(b []byte) *InvalidLengthError {
	h := decodeHeaderFields(b)
	return &InvalidLengthError{Header: &h, Length: int(binary.BigEndian.Uint16(b[2:4])), Received: len(b) - 4}
}

// UnmarshalBinary decodes exactly one frame. Unsupported versions return
// UnsupportedVersionError before any framing check. Payload is copied.
// Spare bits are ignored. A failed decode leaves the receiver unchanged.
// A complete header with inconsistent Length returns InvalidLengthError;
// an incomplete header returns io.ErrUnexpectedEOF (TS 29.244 V20.2.0 clause 7.6.3).
func (h *Header) UnmarshalBinary(b []byte) error {
	if h == nil {
		return ErrNilMessage
	}
	v, err := ParseHeader(b)
	if err != nil {
		return err
	}
	v.Payload = bytes.Clone(v.Payload)
	*h = *v
	return nil
}

func parseHeader(b []byte, standalone bool) (*Header, error) {
	n, err := frameSize(b)
	if err != nil {
		return nil, err
	}
	if standalone && b[0]&4 != 0 {
		return nil, ErrBundledMessage
	}
	if n != len(b) {
		return nil, invalidLength(b)
	}
	v := decodeHeaderFields(b)
	v.Payload = b[v.headerLen():n:n]
	return &v, nil
}

func (h *Header) headerLen() int {
	if h.HasSEID() {
		return 16
	}
	return 8
}

// MarshalLen returns the complete encoded size, or zero for a nil header.
func (h *Header) MarshalLen() int {
	if h == nil {
		return 0
	}
	return h.headerLen() + len(h.Payload)
}

// Version returns the three-bit version, or zero for nil.
func (h *Header) Version() int {
	if h == nil {
		return 0
	}
	return int(h.Flags >> 5)
}

// MessageType returns the wire message type, or zero for nil.
func (h *Header) MessageType() uint8 {
	if h == nil {
		return 0
	}
	return h.Type
}
func (h *Header) seid() uint64 {
	if !h.HasSEID() {
		return 0
	}
	return h.SEID
}

// SetSEID sets the session endpoint identifier. Node message types reject it.
func (h *Header) SetSEID(seid uint64) error {
	if h == nil {
		return ErrNilMessage
	}
	if isNodeType(h.Type) {
		return ErrInvalidHeader
	}
	h.Flags |= 1
	h.SEID = seid
	return nil
}

// Sequence returns the sequence number, or zero for nil.
func (h *Header) Sequence() uint32 {
	if h == nil {
		return 0
	}
	return h.SequenceNumber
}

// SetSequenceNumber assigns the sequence number. Encoding rejects values above
// 0xffffff rather than silently truncating them.
func (h *Header) SetSequenceNumber(seq uint32) {
	if h != nil {
		h.SequenceNumber = seq
	}
}

// SetMP enables priority with an unshifted value from 0 to 15. It changes no
// neighbouring flag. Node headers reject priority. Invalid input leaves h unchanged.
// TS 29.244 V20.2.0 clause 7.2.2.4.1.
func (h *Header) SetMP(priority uint8) error {
	if h == nil {
		return ErrNilMessage
	}
	if !h.HasSEID() || priority > 15 {
		return ErrInvalidPriority
	}
	h.Flags |= 2
	h.MessagePriority = priority
	return nil
}

// ClearMP removes priority and clears its stored value.
func (h *Header) ClearMP() {
	if h != nil {
		h.Flags &^= 2
		h.MessagePriority = 0
	}
}

// MP returns the priority value; it returns zero when priority is absent.
func (h *Header) MP() uint8 {
	if !h.HasSEID() || !h.HasMP() {
		return 0
	}
	return h.MessagePriority
}

// String returns a readable summary of header fields.
func (h *Header) String() string {
	return h.stringWithLen(h.MarshalLen() - 4)
}

func (h *Header) stringWithLen(wireLen int) string {
	if h == nil {
		return "<nil>"
	}
	seid := ""
	if h.HasSEID() {
		seid = ", SEID: <redacted>"
	}
	return fmt.Sprintf("{Version: %d, FO: %t, MP: %t, S: %t, Type: %d (%s), Length: %d%s, Sequence: %d, Priority: %d}", h.Version(), h.HasFO(), h.HasMP(), h.HasSEID(), h.Type, MessageTypeName(h.Type), wireLen, seid, h.SequenceNumber, h.MP())
}
