// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"
	"strings"
	"unicode/utf8"

	identity "github.com/gomaja/go-3gpp-identity"
	"github.com/gomaja/go-tbcd"
)

// NewUserID creates a User ID with the selected IMSI, IMEI, MSISDN and NAI.
func NewUserID(flags uint8, imsi, imei, msisdn, nai string) *IE {
	return NewUserIDFromFields(NewUserIDFields(flags, imsi, imei, msisdn, nai))
}

// NewUserIDFromFields encodes all selected User ID fields.
func NewUserIDFromFields(fields *UserIDFields) *IE {
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(UserID, err)
	}
	return New(UserID, b)
}

// UserID returns the decoded User ID fields.
func (i *IE) UserID() (*UserIDFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}
	if i.Type != UserID {
		return nil, &InvalidTypeError{Type: i.Type}
	}
	if i.err != nil {
		return nil, i.err
	}
	return ParseUserIDFields(i.Payload)
}

// UserIDFields represents TS 29.244 V20.2.0 clause 8.2.101.
type UserIDFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// IMSI is the international mobile subscriber identity.
	IMSI string
	// IMEI holds a 15-digit IMEI or a 16-digit IMEISV.
	IMEI string
	// MSISDN is the mobile subscriber number.
	MSISDN string
	// NAI is the network access identifier.
	NAI string
	// SUPI is the subscription permanent identifier.
	SUPI string
	// GPSI is the generic public subscription identifier.
	GPSI string
	// PEI is the permanent equipment identifier.
	PEI string
}

// NewUserIDFields creates fields for the four legacy identity flags.
func NewUserIDFields(flags uint8, imsi, imei, msisdn, nai string) *UserIDFields {
	return &UserIDFields{Flags: flags, IMSI: imsi, IMEI: imei, MSISDN: msisdn, NAI: nai}
}

// TS 29.244 V20.2.0 Figure 8.2.101-1 orders the fields by flag bit.
const (
	userIMSI = iota
	userIMEI
	userMSISDN
	userNAI
	userSUPI
	userGPSI
	userPEI
)

// identities lists fields in bit order. Fields before NAI use decimal TBCD.
func (f *UserIDFields) identities() [7]*string {
	return [7]*string{&f.IMSI, &f.IMEI, &f.MSISDN, &f.NAI, &f.SUPI, &f.GPSI, &f.PEI}
}

// ParseUserIDFields parses b into UserIDFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseUserIDFields(b []byte) (*UserIDFields, error) {
	f := &UserIDFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields on success, ignoring the spare bit.
// The decoded fields retain no references to b.
func (f *UserIDFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if len(b) == 0 {
		return io.ErrUnexpectedEOF
	}
	v := UserIDFields{Flags: b[0] & 0x7f}
	offset := 1
	for n, dst := range v.identities() {
		if v.Flags&(1<<n) == 0 {
			continue
		}
		raw, err := takeLength8(b, &offset)
		if err != nil {
			return err
		}
		if n < userNAI {
			*dst, err = decodeUserDigits(raw)
			if err != nil {
				return err
			}
		} else {
			*dst = string(raw)
		}
	}
	if err := v.validateIdentities(); err != nil {
		return err
	}
	*f = v
	return nil
}

// TS 29.244 §8.2.101 refers to TS 29.274 §§8.3, 8.10 and 8.11.
// Decode first to preserve the cause of misplaced fillers. Empty and
// padded identities return ErrInvalidValue directly.
func decodeUserDigits(raw []byte) (string, error) {
	digits, err := tbcd.Decode(raw)
	if err != nil {
		return "", invalidIdentity("invalid user identity", err)
	}
	if len(raw) == 0 || tbcd.ValidateCanonical(raw) != nil {
		return "", ErrInvalidValue
	}
	return digits, nil
}

// Marshal returns the encoded User ID fields.
func (f *UserIDFields) Marshal() ([]byte, error) {
	if err := f.validateIdentities(); err != nil {
		return nil, err
	}
	b := make([]byte, f.MarshalLen())
	if err := f.writeTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalTo writes the selected identities with one-octet lengths.
func (f *UserIDFields) MarshalTo(b []byte) error {
	if err := f.validateIdentities(); err != nil {
		return err
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}
	return f.writeTo(b)
}

func (f *UserIDFields) writeTo(b []byte) error {
	b[0] = f.Flags
	offset := 1
	for n, src := range f.identities() {
		if f.Flags&(1<<n) == 0 {
			continue
		}
		var size int
		if n < userNAI {
			encoded, err := tbcd.AppendEncode(b[offset+1:offset+1], *src)
			if err != nil {
				return invalidIdentity("invalid user identity", err)
			}
			size = len(encoded)
		} else {
			size = copy(b[offset+1:], *src)
		}
		b[offset] = byte(size)
		offset += 1 + size
	}
	return nil
}

// MarshalLen returns the encoded size of the selected identities.
func (f *UserIDFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	size := 1
	for n, src := range f.identities() {
		if f.Flags&(1<<n) == 0 {
			continue
		}
		length := len(*src)
		if n < userNAI {
			length = length/2 + length%2
		}
		size += 1 + length
	}
	return size
}

// TS 29.244 V20.2.0 clause 8.2.101 refers to TS 29.274 clauses 8.3, 8.10
// and 8.11 for the decimal fields and TS 29.571 clause 5.3.2 for 5GS IDs.
func (f *UserIDFields) validateIdentities() error {
	if f == nil {
		return ErrIENotFound
	}
	if f.Flags == 0 || f.Flags&0x80 != 0 {
		return ErrInvalidValue
	}
	for n, src := range f.identities() {
		s := *src
		if f.Flags&(1<<n) == 0 {
			if s != "" {
				return ErrInvalidValue
			}
			continue
		}
		if n >= userNAI {
			if len(s) > 255 {
				return ErrInvalidLength
			}
			if s == "" || !utf8.ValidString(s) {
				return ErrInvalidValue
			}
		}
		var err error
		switch n {
		case userIMSI:
			// TS 23.003 clauses 2.2–2.3 imply 6 to 15 digits.
			err = identity.ValidateIMSI(s)
		case userIMEI:
			if len(s) == 16 {
				err = identity.ValidateIMEISV(s)
			} else {
				err = identity.ValidateIMEI(s)
			}
		case userMSISDN:
			if len(s) == 0 || len(s) > 15 {
				return ErrInvalidValue
			}
			for i := range len(s) {
				if s[i] < '0' || s[i] > '9' {
					return ErrInvalidValue
				}
			}
		case userSUPI:
			if len(s) <= 4 || !strings.HasPrefix(s, "gci-") && !strings.HasPrefix(s, "gli-") {
				return ErrInvalidValue
			}
		case userGPSI:
			id, ok := strings.CutPrefix(s, "extid-")
			local, domain, found := strings.Cut(id, "@")
			if !ok || !found || local == "" || domain == "" || strings.Contains(domain, "@") {
				return ErrInvalidValue
			}
		case userPEI:
			if !validUserPEI(s) {
				return ErrInvalidValue
			}
		}
		if err != nil {
			return invalidIdentity("invalid user identity", err)
		}
	}
	return nil
}

// TS 29.571 V20.1.0 clause 5.3.2, Pei: MAC/EUI octets are hyphen-separated.
func validUserPEI(s string) bool {
	parts := strings.Split(s, "-")
	n := 6
	switch parts[0] {
	case "mac":
		if len(parts) == 8 && parts[7] == "untrusted" {
			parts = parts[:7]
		}
	case "eui":
		n = 8
	default:
		return false
	}
	if len(parts) != n+1 {
		return false
	}
	for _, part := range parts[1:] {
		if len(part) != 2 {
			return false
		}
		for _, c := range part {
			switch {
			case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
			default:
				return false
			}
		}
	}
	return true
}
