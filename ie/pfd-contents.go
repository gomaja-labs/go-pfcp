// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"encoding/binary"
	"io"
)

// DomainNameAndProtocol is one complete additional pair in
// TS 29.244 V20.2.0 Figure 8.2.39-4.
type DomainNameAndProtocol struct {
	// DomainName identifies the domain.
	DomainName string
	// DomainNameProtocol names the protocol for this domain.
	DomainNameProtocol string
}

// NewPFDContents creates a new PFDContents IE.
// TS 29.244 V20.2.0 clause 8.2.39 defines the length-delimited content;
// clause 5.2.1A.4 note 2 leaves Custom PFD Content interpretation implementation specific.
func NewPFDContents(fd, url, dn string, cp []byte, dnp string, afd, aurl []string, adnp []DomainNameAndProtocol) *IE {
	f := NewPFDContentsFields(fd, url, dn, cp, dnp, afd, aurl, adnp)
	b, err := f.Marshal()
	if err != nil {
		return newInvalidFieldsIE(PFDContents, err)
	}

	return New(PFDContents, b)
}

// PFDContents returns PFDContents in structured format if the type of IE matches.
//
// This IE has a complex payload that costs much when parsing.
func (i *IE) PFDContents() (*PFDContentsFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case PFDContents:
		s, err := ParsePFDContentsFields(i.Payload)
		if err != nil {
			return nil, err
		}
		return s, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// PFDContentsFields represents a fields contained in PFDContents IE.
type PFDContentsFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// FDLength is the encoded flow description length in octets.
	FDLength uint16
	// FlowDescription is the flow description.
	FlowDescription string
	// URLLength is the encoded URL length in octets.
	URLLength uint16
	// URL is the URL.
	URL string
	// DNLength is the encoded domain name length in octets.
	DNLength uint16
	// DomainName is the domain name.
	DomainName string
	// CPLength is the encoded custom PFD content length in octets.
	CPLength uint16
	// CustomPFDContent is the custom PFD content.
	CustomPFDContent []byte
	// DNPLength is the encoded domain name protocol length in octets.
	DNPLength uint16
	// DomainNameProtocol is the domain name protocol.
	DomainNameProtocol string
	// AFDLength is the encoded additional flow descriptions length in octets.
	AFDLength uint16
	// AdditionalFlowDescription is the additional flow description.
	AdditionalFlowDescription []string
	// AURLLength is the encoded additional URLs length in octets.
	AURLLength uint16
	// AdditionalURL is the additional URL.
	AdditionalURL []string
	// ADNPLength is the encoded additional domain names and protocols length in octets.
	ADNPLength uint16
	// AdditionalDomainNameAndProtocol is the additional domain name and protocol.
	AdditionalDomainNameAndProtocol []DomainNameAndProtocol
}

// NewPFDContentsFields creates a new NewPFDContentsFields.
func NewPFDContentsFields(fd, url, dn string, cp []byte, dnp string, afd, aurl []string, adnp []DomainNameAndProtocol) *PFDContentsFields {
	f := &PFDContentsFields{}
	if fd != "" {
		f.FlowDescription = fd
		f.FDLength = uint16(len(fd))
		f.SetFDFlag()
	}

	if url != "" {
		f.URL = url
		f.URLLength = uint16(len(url))
		f.SetURLFlag()
	}

	if dn != "" {
		f.DomainName = dn
		f.DNLength = uint16(len(dn))
		f.SetDNFlag()
	}

	if len(cp) != 0 {
		f.CustomPFDContent = cp
		f.CPLength = uint16(len(cp))
		f.SetCPFlag()
	}

	if dnp != "" {
		f.DomainNameProtocol = dnp
		f.DNPLength = uint16(len(dnp))
		f.SetDNPFlag()
	}

	// Retain invalid lists so MarshalTo can report ErrInvalidLength.
	if len(afd) > 0 {
		f.AdditionalFlowDescription = afd
		f.AFDLength, _ = pfdListLength(afd)
		f.SetAFDFlag()
	}

	if len(aurl) > 0 {
		f.AdditionalURL = aurl
		f.AURLLength, _ = pfdListLength(aurl)
		f.SetAURLFlag()
	}

	if len(adnp) > 0 {
		f.AdditionalDomainNameAndProtocol = adnp
		f.ADNPLength, _ = pfdPairLength(adnp)
		f.SetADNPFlag()
	}

	return f
}

// HasADNP reports whether ADNP flag is set.
func (f *PFDContentsFields) HasADNP() bool {
	if f == nil {
		return false
	}

	return has8thBit(f.Flags)
}

// SetADNPFlag sets ADNP flag in PFDContents.
func (f *PFDContentsFields) SetADNPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x80
}

// HasAURL reports whether AURL flag is set.
func (f *PFDContentsFields) HasAURL() bool {
	if f == nil {
		return false
	}

	return has7thBit(f.Flags)
}

// SetAURLFlag sets AURL flag in PFDContents.
func (f *PFDContentsFields) SetAURLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x40
}

// HasAFD reports whether AFD flag is set.
func (f *PFDContentsFields) HasAFD() bool {
	if f == nil {
		return false
	}

	return has6thBit(f.Flags)
}

// SetAFDFlag sets AFD flag in PFDContents.
func (f *PFDContentsFields) SetAFDFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x20
}

// HasDNP reports whether DNP flag is set.
func (f *PFDContentsFields) HasDNP() bool {
	if f == nil {
		return false
	}

	return has5thBit(f.Flags)
}

// SetDNPFlag sets DNP flag in PFDContents.
func (f *PFDContentsFields) SetDNPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x10
}

// HasCP reports whether CP flag is set.
func (f *PFDContentsFields) HasCP() bool {
	if f == nil {
		return false
	}

	return has4thBit(f.Flags)
}

// SetCPFlag sets CP flag in PFDContents.
func (f *PFDContentsFields) SetCPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x08
}

// HasDN reports whether DN flag is set.
func (f *PFDContentsFields) HasDN() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetDNFlag sets DN flag in PFDContents.
func (f *PFDContentsFields) SetDNFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasURL reports whether URL flag is set.
func (f *PFDContentsFields) HasURL() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetURLFlag sets URL flag in PFDContents.
func (f *PFDContentsFields) SetURLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasFD reports whether FD flag is set.
func (f *PFDContentsFields) HasFD() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetFDFlag sets FD flag in PFDContents.
func (f *PFDContentsFields) SetFDFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParsePFDContentsFields parses b into PFDContentsFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParsePFDContentsFields(b []byte) (*PFDContentsFields, error) {
	f := &PFDContentsFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// TS 29.244 V20.2.0 clause 8.2.39: each present value, including each
// instance in an additional-values field, is preceded by a two-octet length.
// The decoded fields retain no references to b.
func (f *PFDContentsFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}

	if len(b) < 2 {
		return io.ErrUnexpectedEOF
	}
	tmp := PFDContentsFields{Flags: b[0]}
	offset := 2
	fields := []struct {
		bit    uint8
		length *uint16
		value  *string
		list   *[]string
		octets *[]byte
	}{
		{1, &tmp.FDLength, &tmp.FlowDescription, nil, nil},
		{2, &tmp.URLLength, &tmp.URL, nil, nil},
		{4, &tmp.DNLength, &tmp.DomainName, nil, nil},
		{8, &tmp.CPLength, nil, nil, &tmp.CustomPFDContent},
		{16, &tmp.DNPLength, &tmp.DomainNameProtocol, nil, nil},
		{32, &tmp.AFDLength, nil, &tmp.AdditionalFlowDescription, nil},
		{64, &tmp.AURLLength, nil, &tmp.AdditionalURL, nil},
	}
	for _, field := range fields {
		if tmp.Flags&field.bit == 0 {
			continue
		}
		value, err := takeLength16(b, &offset)
		if err != nil {
			return err
		}
		*field.length = uint16(len(value))
		if field.octets != nil {
			*field.octets = append([]byte(nil), value...)
			continue
		}
		if field.value != nil {
			*field.value = string(value)
			continue
		}
		for at := 0; at < len(value); {
			instance, err := takeLength16(value, &at)
			if err != nil {
				return err
			}
			*field.list = append(*field.list, string(instance))
		}
	}
	if tmp.HasADNP() {
		pairs, err := takeLength16(b, &offset)
		if err != nil {
			return err
		}
		tmp.ADNPLength = uint16(len(pairs))
		for at := 0; at < len(pairs); {
			name, err := takeLength16(pairs, &at)
			if err != nil {
				return err
			}
			proto, err := takeLength16(pairs, &at)
			if err != nil {
				return err
			}
			tmp.AdditionalDomainNameAndProtocol = append(tmp.AdditionalDomainNameAndProtocol, DomainNameAndProtocol{DomainName: string(name), DomainNameProtocol: string(proto)})
		}
	}
	if err := tmp.validateDomains(); err != nil {
		return err
	}
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of PFDContentsFields.
func (f *PFDContentsFields) Marshal() ([]byte, error) {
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
func (f *PFDContentsFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if err := f.validateDomains(); err != nil {
		return err
	}
	n := f.MarshalLen()
	if n == 0 {
		return ErrInvalidLength
	}
	if len(b) < n {
		return io.ErrShortBuffer
	}

	b[0] = f.Flags
	// TS 29.244 V20.2.0 clauses 8.1.2 and 8.2.39.
	b[1] = 0
	offset := 2 // 2nd octet is spare

	if f.HasFD() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.FDLength)
		copy(b[offset+2:offset+2+int(f.FDLength)], f.FlowDescription)
		offset += 2 + int(f.FDLength)
	}

	if f.HasURL() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.URLLength)
		copy(b[offset+2:offset+2+int(f.URLLength)], f.URL)
		offset += 2 + int(f.URLLength)
	}

	if f.HasDN() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.DNLength)
		copy(b[offset+2:offset+2+int(f.DNLength)], f.DomainName)
		offset += 2 + int(f.DNLength)
	}

	if f.HasCP() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.CPLength)
		copy(b[offset+2:offset+2+int(f.CPLength)], f.CustomPFDContent)
		offset += 2 + int(f.CPLength)
	}

	if f.HasDNP() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.DNPLength)
		copy(b[offset+2:offset+2+int(f.DNPLength)], f.DomainNameProtocol)
		offset += 2 + int(f.DNPLength)
	}

	if f.HasAFD() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.AFDLength)
		offset += 2
		for _, a := range f.AdditionalFlowDescription {
			l := len(a)
			binary.BigEndian.PutUint16(b[offset:offset+2], uint16(l))
			copy(b[offset+2:offset+2+l], a)
			offset += 2 + l
		}
	}

	if f.HasAURL() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.AURLLength)
		offset += 2
		for _, a := range f.AdditionalURL {
			l := len(a)
			binary.BigEndian.PutUint16(b[offset:offset+2], uint16(l))
			copy(b[offset+2:offset+2+l], a)
			offset += 2 + l
		}
	}

	if f.HasADNP() {
		binary.BigEndian.PutUint16(b[offset:offset+2], f.ADNPLength)
		offset += 2
		for _, pair := range f.AdditionalDomainNameAndProtocol {
			for _, part := range [...]string{pair.DomainName, pair.DomainNameProtocol} {
				binary.BigEndian.PutUint16(b[offset:], uint16(len(part)))
				offset += 2
				offset += copy(b[offset:], part)
			}
		}
	}

	return nil
}

// MarshalLen returns the encoded size, or zero for nil or invalid lengths.
func (f *PFDContentsFields) MarshalLen() int {
	if f == nil || !f.validLengths() {
		return 0
	}

	l := 2 // Flag + Spare

	if f.HasFD() {
		l += 2 + int(f.FDLength)
	}

	if f.HasURL() {
		l += 2 + int(f.URLLength)
	}

	if f.HasDN() {
		l += 2 + int(f.DNLength)
	}

	if f.HasCP() {
		l += 2 + int(f.CPLength)
	}

	if f.HasDNP() {
		l += 2 + int(f.DNPLength)
	}

	if f.HasAFD() {
		l += 2 + int(f.AFDLength)
	}

	if f.HasAURL() {
		l += 2 + int(f.AURLLength)
	}

	if f.HasADNP() {
		l += 2 + int(f.ADNPLength)
	}

	if l > 65535 {
		return 0
	}
	return l
}

// TS 29.244 V20.2.0 clause 8.2.39. Reserve each length prefix before
// adding the value so even an arbitrarily large list cannot wrap an int.
func pfdListLength(values []string) (uint16, bool) {
	remaining := 65535
	for _, value := range values {
		if len(value) > remaining-2 {
			return 0, false
		}
		remaining -= 2 + len(value)
	}
	return uint16(65535 - remaining), true
}

func pfdPairLength(pairs []DomainNameAndProtocol) (uint16, bool) {
	remaining := 65535
	for _, pair := range pairs {
		for _, value := range [...]string{pair.DomainName, pair.DomainNameProtocol} {
			if len(value) > remaining-2 {
				return 0, false
			}
			remaining -= 2 + len(value)
		}
	}
	return uint16(65535 - remaining), true
}

// Length metadata must agree with the values before any write. This also
// detects constructor input lengths that cannot fit in sixteen bits.
func (f *PFDContentsFields) validLengths() bool {
	for _, field := range []struct {
		present bool
		length  uint16
		size    int
	}{
		{f.HasFD(), f.FDLength, len(f.FlowDescription)},
		{f.HasURL(), f.URLLength, len(f.URL)},
		{f.HasDN(), f.DNLength, len(f.DomainName)},
		{f.HasCP(), f.CPLength, len(f.CustomPFDContent)},
		{f.HasDNP(), f.DNPLength, len(f.DomainNameProtocol)},
	} {
		if field.present && field.size != int(field.length) {
			return false
		}
	}
	for _, field := range []struct {
		present bool
		length  uint16
		values  []string
	}{
		{f.HasAFD(), f.AFDLength, f.AdditionalFlowDescription},
		{f.HasAURL(), f.AURLLength, f.AdditionalURL},
	} {
		if !field.present {
			continue
		}
		if length, ok := pfdListLength(field.values); !ok || length != field.length {
			return false
		}
	}
	length, ok := pfdPairLength(f.AdditionalDomainNameAndProtocol)
	return ok && length == f.ADNPLength
}

// TS 29.244 V20.2.0 clause 8.2.39, octet 5 bit 5 and Figure 8.2.39-4.
func (f *PFDContentsFields) validateDomains() error {
	if f.HasDNP() && (!f.HasDN() || f.DomainName == "") || !f.HasDNP() && (f.DNPLength != 0 || f.DomainNameProtocol != "") {
		return ErrInvalidValue
	}
	if f.HasADNP() != (len(f.AdditionalDomainNameAndProtocol) > 0) {
		return ErrInvalidValue
	}
	for _, p := range f.AdditionalDomainNameAndProtocol {
		if p.DomainName == "" || p.DomainNameProtocol == "" {
			return ErrInvalidValue
		}
	}
	return nil
}
