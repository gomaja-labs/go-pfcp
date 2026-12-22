// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package message

import (
	"bytes"
	"errors"

	"github.com/gomaja-labs/go-pfcp/ie"
)

//go:generate go run ../internal/cmd/pfcpgen -target message

// Message is an interface that defines PFCP messages.
type Message interface {
	// MarshalTo encodes the message into a buffer of at least MarshalLen bytes.
	MarshalTo([]byte) error
	// UnmarshalBinary replaces the receiver with one owned frame.
	UnmarshalBinary(b []byte) error
	// MarshalLen returns the encoded size in octets.
	MarshalLen() int
	// MessageType returns the PFCP message type.
	MessageType() uint8
	// MessageTypeName returns the specification name of the message type.
	MessageTypeName() string
	// Version returns the received or constructed PFCP version.
	Version() int
	// SEID returns the session endpoint identifier, or zero for node messages.
	SEID() uint64
	// Sequence returns the transaction sequence number.
	Sequence() uint32
	// SetSequenceNumber sets the sequence; encoding checks its 24-bit range.
	SetSequenceNumber(seq uint32)
	// IsRequest reports whether the message type is a request.
	IsRequest() bool
}

// ParseOptions controls standalone and datagram decoding. Negative limits
// return ie.ErrInvalidValue.
type ParseOptions struct {
	// IE applies to all frames combined. CopyInput copies the outer input once.
	IE ie.DecodeOptions
	// MaxFrames counts attempted frames, including failures. Zero relies on
	// the minimum frame size and the input length.
	MaxFrames int
	// StrictGrouped rejects malformed grouped values instead of preserving them.
	StrictGrouped bool
}

type frameMessage interface {
	Message
	setFrame(*Header, []*ie.IE)
}

func (o ParseOptions) decoder() (ie.Decoder, error) {
	if o.MaxFrames < 0 {
		return ie.Decoder{}, ie.ErrInvalidValue
	}
	opts := o.IE
	opts.CopyInput = false
	return opts.NewDecoder()
}

// Parse decodes exactly one standalone message, borrowing b. FO is rejected.
// Use ParseDatagram for UDP payloads that may contain bundles.
func Parse(b []byte) (Message, error) { return ParseOptions{}.Parse(b) }

// Parse decodes one standalone message, borrowing b unless IE.CopyInput is set.
func (o ParseOptions) Parse(b []byte) (Message, error) {
	d, err := o.decoder()
	if err != nil {
		return nil, err
	}
	h, err := parseHeader(b, true)
	if err != nil {
		return nil, err
	}
	if o.IE.CopyInput {
		h.Payload = bytes.Clone(h.Payload)
	}
	m := newMessage(h.Type)
	if err := unmarshalFrame(m, h, 0, o.StrictGrouped, &d); err != nil {
		return nil, err
	}
	return m, nil
}

// Typed decoders permit FO on a single, already separated frame.
func decodeTyped(m frameMessage, b []byte, expected uint8, own bool) error {
	h, err := ParseHeader(b)
	if err != nil {
		return err
	}
	if own {
		h.Payload = bytes.Clone(h.Payload)
	}
	return unmarshalFrame(m, h, expected, false, &ie.Decoder{})
}

// unmarshalFrame consumes a framed header exactly once. Only publish fields
// after the whole body succeeds (TS 29.244 V20.2.0 clauses 7.6.3, 7.6.7).
func unmarshalFrame(m frameMessage, h *Header, expected uint8, strict bool, d *ie.Decoder) error {
	if err := h.validate(); err != nil {
		return err
	}
	if expected != 0 && h.Type != expected {
		return ErrInvalidHeader
	}
	if h.Type == MsgTypeVersionNotSupportedResponse && len(h.Payload) != 0 {
		return ErrInvalidLength
	}
	var ies []*ie.IE
	var err error
	if strict {
		ies, err = d.ParseMultiIEs(h.Payload)
	} else {
		ies, err = d.ParseMessageIEs(h.Payload)
	}
	if err != nil {
		var de *ie.DecodeError
		if errors.As(err, &de) && de.HasLocation {
			de.Offset += h.headerLen()
		}
		return err
	}
	m.setFrame(h, ies)
	return nil
}
