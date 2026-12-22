// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"
	"strings"
)

// HeaderType definitions.
const (
	// HeaderTypeHTTP selects HTTP.
	HeaderTypeHTTP uint8 = 0
)

// NewHeaderEnrichment creates a new HeaderEnrichment IE.
func NewHeaderEnrichment(typ uint8, name, value string) *IE {
	fields := NewHeaderEnrichmentFields(typ, name, value)
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(HeaderEnrichment, err)
	}

	return New(HeaderEnrichment, b)
}

// HeaderEnrichment returns HeaderEnrichment in *HeaderEnrichmentFields if the type of IE matches.
func (i *IE) HeaderEnrichment() (*HeaderEnrichmentFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case HeaderEnrichment:
		f, err := ParseHeaderEnrichmentFields(i.Payload)
		if err != nil {
			return nil, err
		}
		return f, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// HeaderEnrichmentFields represents a fields contained in HeaderEnrichment IE.
type HeaderEnrichmentFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// HeaderType is the header type.
	HeaderType uint8
	// NameLength is the encoded name length in octets.
	NameLength uint8
	// HeaderFieldName is the header name to insert.
	HeaderFieldName string
	// ValueLength is the encoded value length in octets.
	ValueLength uint8
	// HeaderFieldValue is the header value to insert.
	HeaderFieldValue string
}

// NewHeaderEnrichmentFields creates a new HeaderEnrichmentFields.
func NewHeaderEnrichmentFields(typ uint8, name, value string) *HeaderEnrichmentFields {
	return &HeaderEnrichmentFields{
		HeaderType:       typ,
		NameLength:       uint8(len(name)),
		HeaderFieldName:  name,
		ValueLength:      uint8(len(value)),
		HeaderFieldValue: value,
	}
}

// ParseHeaderEnrichmentFields parses b into HeaderEnrichmentFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseHeaderEnrichmentFields(b []byte) (*HeaderEnrichmentFields, error) {
	f := &HeaderEnrichmentFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// The decoded fields retain no references to b.
func (f *HeaderEnrichmentFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp HeaderEnrichmentFields

	l := len(b)
	if l < 2 {
		return io.ErrUnexpectedEOF
	}

	tmp.HeaderType = b[0] & 0x1f
	tmp.NameLength = b[1]
	offset := 2

	if l < offset+int(tmp.NameLength) {
		return io.ErrUnexpectedEOF
	}
	tmp.HeaderFieldName = string(b[offset : offset+int(tmp.NameLength)])
	offset += int(tmp.NameLength)

	if l < offset+1 {
		return io.ErrUnexpectedEOF
	}
	tmp.ValueLength = b[offset]
	offset++

	if l < offset+int(tmp.ValueLength) {
		return io.ErrUnexpectedEOF
	}
	tmp.HeaderFieldValue = string(b[offset : offset+int(tmp.ValueLength)])

	if !tmp.validHTTP() {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of HeaderEnrichmentFields.
func (f *HeaderEnrichmentFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// TS 29.244 V20.2.0 clause 8.2.67 and RFC 9110 §§5.1, 5.5 and 5.6.2.
func (f *HeaderEnrichmentFields) validHTTP() bool {
	if f.Flags != 0 || f.HeaderType != HeaderTypeHTTP || f.HeaderFieldName == "" {
		return false
	}
	// RFC 9110 §5.5 defines field-vchar in octets, including obs-text.
	value := f.HeaderFieldValue
	for i := range len(value) {
		c := value[i]
		if c == ' ' || c == '\t' {
			if i == 0 || i == len(value)-1 {
				return false
			}
		} else if c < 0x21 || c == 0x7f {
			return false
		}
	}
	for _, c := range f.HeaderFieldName {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", c) {
			continue
		}
		return false
	}
	return true
}

// MarshalTo writes the encoded fields to b.
// TS 29.244 V20.2.0 clause 8.2.67: name and value use one-octet lengths.
func (f *HeaderEnrichmentFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if f.MarshalLen() > 65535 {
		return ErrInvalidLength
	}
	if int(f.NameLength) != len(f.HeaderFieldName) || int(f.ValueLength) != len(f.HeaderFieldValue) {
		return ErrInvalidLength
	}
	if !f.validHTTP() {
		return ErrInvalidValue
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}

	l := len(b)
	if l < 2 {
		return io.ErrShortBuffer
	}

	b[0] = f.HeaderType
	b[1] = f.NameLength
	offset := 2

	copy(b[offset:offset+int(f.NameLength)], f.HeaderFieldName)
	offset += int(f.NameLength)

	b[offset] = f.ValueLength
	offset++

	copy(b[offset:offset+int(f.ValueLength)], f.HeaderFieldValue)

	return nil
}

// MarshalLen returns field length in integer.
func (f *HeaderEnrichmentFields) MarshalLen() int {
	if f == nil {
		return 0
	}

	l := 3
	l += len(f.HeaderFieldName)
	l += len(f.HeaderFieldValue)

	return l
}
