package ie

import "io"

// L2TPAuthenticationFlags selects the optional authentication values.
type L2TPAuthenticationFlags uint8

const (
	// L2TPAuthenticationPAN selects PAN.
	L2TPAuthenticationPAN L2TPAuthenticationFlags = 1
	// L2TPAuthenticationPAC selects PAC.
	L2TPAuthenticationPAC L2TPAuthenticationFlags = 2
	// L2TPAuthenticationPAR selects PAR.
	L2TPAuthenticationPAR L2TPAuthenticationFlags = 4
	// L2TPAuthenticationPAI selects PAI.
	L2TPAuthenticationPAI L2TPAuthenticationFlags = 8
)

// L2TPUserAuthenticationFields is the structured value of L2TPUserAuthentication.
// TS 29.244 V20.2.0 clause 8.2.187.
// Proxy Authen ID is one octet as Figure 8.2.187-1 specifies: RFC 2661
// section 4.4.5 reserves the high octet of the AVP's two-octet value as zero.
type L2TPUserAuthenticationFields struct {
	// Type selects the authentication method.
	Type uint16
	// Flags contains the presence and option bits.
	Flags L2TPAuthenticationFlags
	// Name is the name.
	Name []byte
	// Challenge is the challenge.
	Challenge []byte
	// Response is the response.
	Response []byte
	// ID is the authentication identifier.
	ID uint8
}

// NewL2TPUserAuthentication creates an IE, retaining invalid arguments as an encoding error.
// TS 29.244 V20.2.0 clause 8.2.187.
func NewL2TPUserAuthentication(fields L2TPUserAuthenticationFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(L2TPUserAuthentication, b, err)
}

// L2TPUserAuthentication returns the known fields, ignoring explicitly allowed extensions.
// TS 29.244 V20.2.0 clauses 8.2.187 and 8.1.2.
func (i *IE) L2TPUserAuthentication() (*L2TPUserAuthenticationFields, error) {
	b, e := addedValuePayload(i, L2TPUserAuthentication, 3, false)
	if e != nil {
		return nil, e
	}
	f, e := ParseL2TPUserAuthenticationFields(b)
	if e != nil {
		return nil, &DecodeError{Type: L2TPUserAuthentication, Err: e}
	}
	return f, nil
}

// ParseL2TPUserAuthenticationFields decodes fields according to clause 8.2.187.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseL2TPUserAuthenticationFields(b []byte) (*L2TPUserAuthenticationFields, error) {
	f := &L2TPUserAuthenticationFields{}
	if e := f.UnmarshalBinary(b); e != nil {
		return nil, e
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *L2TPUserAuthenticationFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp L2TPUserAuthenticationFields
	r := &addedReader{b: b}
	tmp.Type = r.u16()
	tmp.Flags = L2TPAuthenticationFlags(r.u8() & 15)
	if tmp.Flags&1 != 0 {
		tmp.Name = append([]byte(nil), r.take(int(r.u8()))...)
	}
	if tmp.Flags&2 != 0 {
		tmp.Challenge = append([]byte(nil), r.take(int(r.u8()))...)
	}
	if tmp.Flags&4 != 0 {
		tmp.Response = append([]byte(nil), r.take(int(r.u8()))...)
	}
	if tmp.Flags&8 != 0 {
		tmp.ID = r.u8()
	}
	if r.err != nil {
		return r.err
	}
	if !tmp.valid() {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

func (f *L2TPUserAuthenticationFields) valid() bool {
	var required L2TPAuthenticationFlags
	switch f.Type {
	case 1:
		required = 5
	case 2, 5:
		required = 15
	case 3:
		required = 13
	}
	if f.Flags&required != required {
		return false
	}
	return f.Flags&^15 == 0 && len(f.Name) <= 255 && len(f.Challenge) <= 255 && len(f.Response) <= 255 && (f.Flags&1 != 0 || len(f.Name) == 0) && (f.Flags&2 != 0 || len(f.Challenge) == 0) && (f.Flags&4 != 0 || len(f.Response) == 0) && (f.Flags&8 != 0 || f.ID == 0)
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *L2TPUserAuthenticationFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid() {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *L2TPUserAuthenticationFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	n := 3
	if f.Flags&L2TPAuthenticationPAN != 0 {
		n += 1 + len(f.Name)
	}
	if f.Flags&L2TPAuthenticationPAC != 0 {
		n += 1 + len(f.Challenge)
	}
	if f.Flags&L2TPAuthenticationPAR != 0 {
		n += 1 + len(f.Response)
	}
	if f.Flags&L2TPAuthenticationPAI != 0 {
		n++
	}
	return n
}

// MarshalTo writes the fields to b.
func (f *L2TPUserAuthenticationFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.valid() {
		return ErrInvalidValue
	}
	n := f.MarshalLen()
	if len(b) < n {
		return io.ErrShortBuffer
	}
	f.appendTo(b[:0:n])
	return nil
}

func (f *L2TPUserAuthenticationFields) appendTo(b []byte) []byte {
	b = addedPut16(b, f.Type)
	b = append(b, byte(f.Flags))
	if f.Flags&1 != 0 {
		b = append(b, byte(len(f.Name)))
		b = append(b, f.Name...)
	}
	if f.Flags&2 != 0 {
		b = append(b, byte(len(f.Challenge)))
		b = append(b, f.Challenge...)
	}
	if f.Flags&4 != 0 {
		b = append(b, byte(len(f.Response)))
		b = append(b, f.Response...)
	}
	if f.Flags&8 != 0 {
		b = append(b, f.ID)
	}
	return b
}
