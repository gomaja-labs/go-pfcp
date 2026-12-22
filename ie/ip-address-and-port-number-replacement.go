package ie

import (
	"io"
	"net/netip"
)

// IPReplacementFlags selects replacement instructions in octet 5.
type IPReplacementFlags uint8

const (
	// IPReplacementDestinationV4 selects Destination V4.
	IPReplacementDestinationV4 IPReplacementFlags = 1
	// IPReplacementDestinationV6 selects Destination V6.
	IPReplacementDestinationV6 IPReplacementFlags = 2
	// IPReplacementDestinationPort selects Destination Port.
	IPReplacementDestinationPort IPReplacementFlags = 4
	// IPReplacementSourceV4 selects Source V4.
	IPReplacementSourceV4 IPReplacementFlags = 8
	// IPReplacementSourceV6 selects Source V6.
	IPReplacementSourceV6 IPReplacementFlags = 16
	// IPReplacementSourcePort selects Source Port.
	IPReplacementSourcePort IPReplacementFlags = 32
	// IPReplacementUseMappedN6 selects Use Mapped N6.
	IPReplacementUseMappedN6 IPReplacementFlags = 64
)

// IPAddressAndPortNumberReplacementFields is the structured value of IPAddressAndPortNumberReplacement.
// TS 29.244 V20.2.0 clause 8.2.200.
// Flags occupy octet 5 only, as the clause's bit definitions specify; the
// figure's "5 to 6" label is an editorial error. Values start at octet 6.
type IPAddressAndPortNumberReplacementFields struct {
	// Flags contains the presence and option bits.
	Flags IPReplacementFlags
	// DestinationIPv4 is the destination ipv4.
	DestinationIPv4 netip.Addr
	// DestinationIPv6 is the destination ipv6.
	DestinationIPv6 netip.Addr
	// SourceIPv4 is the source ipv4.
	SourceIPv4 netip.Addr
	// SourceIPv6 is the source ipv6.
	SourceIPv6 netip.Addr
	// DestinationPort is the destination port.
	DestinationPort uint16
	// SourcePort is the source port.
	SourcePort uint16
}

// NewIPAddressAndPortNumberReplacement creates an IE, retaining invalid arguments as an encoding error.
// TS 29.244 V20.2.0 clause 8.2.200.
func NewIPAddressAndPortNumberReplacement(fields IPAddressAndPortNumberReplacementFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(IPAddressAndPortNumberReplacement, b, err)
}

// IPAddressAndPortNumberReplacement returns the known fields, ignoring explicitly allowed extensions.
// TS 29.244 V20.2.0 clauses 8.2.200 and 8.1.2.
func (i *IE) IPAddressAndPortNumberReplacement() (*IPAddressAndPortNumberReplacementFields, error) {
	b, e := addedValuePayload(i, IPAddressAndPortNumberReplacement, 1, false)
	if e != nil {
		return nil, e
	}
	f, e := ParseIPAddressAndPortNumberReplacementFields(b)
	if e != nil {
		return nil, &DecodeError{Type: IPAddressAndPortNumberReplacement, Err: e}
	}
	return f, nil
}

// ParseIPAddressAndPortNumberReplacementFields decodes fields according to clause 8.2.200.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseIPAddressAndPortNumberReplacementFields(b []byte) (*IPAddressAndPortNumberReplacementFields, error) {
	f := &IPAddressAndPortNumberReplacementFields{}
	if e := f.UnmarshalBinary(b); e != nil {
		return nil, e
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *IPAddressAndPortNumberReplacementFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp IPAddressAndPortNumberReplacementFields
	r := &addedReader{b: b}
	tmp.Flags = IPReplacementFlags(r.u8() & 127)
	if tmp.Flags&1 != 0 {
		tmp.DestinationIPv4 = r.ip(4)
	}
	if tmp.Flags&2 != 0 {
		tmp.DestinationIPv6 = r.ip(16)
	}
	if tmp.Flags&4 != 0 {
		tmp.DestinationPort = r.u16()
	}
	if tmp.Flags&8 != 0 {
		tmp.SourceIPv4 = r.ip(4)
	}
	if tmp.Flags&16 != 0 {
		tmp.SourceIPv6 = r.ip(16)
	}
	if tmp.Flags&32 != 0 {
		tmp.SourcePort = r.u16()
	}
	if r.err != nil {
		return r.err
	}
	if !tmp.valid(false) {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

func (f *IPAddressAndPortNumberReplacementFields) valid(send bool) bool {
	if f.Flags&IPReplacementUseMappedN6 != 0 {
		if f.Flags != IPReplacementUseMappedN6 {
			return false
		}
	} else if f.Flags&(IPReplacementDestinationV4|IPReplacementDestinationV6|IPReplacementSourceV4|IPReplacementSourceV6) == 0 {
		return false
	}
	return f.Flags&^127 == 0 &&
		((f.Flags&1 != 0 && addedAddressValid(f.DestinationIPv4, 32, send)) || (f.Flags&1 == 0 && !f.DestinationIPv4.IsValid())) &&
		((f.Flags&2 != 0 && addedAddressValid(f.DestinationIPv6, 128, send)) || (f.Flags&2 == 0 && !f.DestinationIPv6.IsValid())) &&
		((f.Flags&8 != 0 && addedAddressValid(f.SourceIPv4, 32, send)) || (f.Flags&8 == 0 && !f.SourceIPv4.IsValid())) &&
		((f.Flags&16 != 0 && addedAddressValid(f.SourceIPv6, 128, send)) || (f.Flags&16 == 0 && !f.SourceIPv6.IsValid())) && (f.Flags&4 != 0 || f.DestinationPort == 0) && (f.Flags&32 != 0 || f.SourcePort == 0)
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *IPAddressAndPortNumberReplacementFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid(true) {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *IPAddressAndPortNumberReplacementFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	n := 1 + (f.DestinationIPv4.BitLen()+f.DestinationIPv6.BitLen()+f.SourceIPv4.BitLen()+f.SourceIPv6.BitLen())/8
	if f.Flags&IPReplacementDestinationPort != 0 {
		n += 2
	}
	if f.Flags&IPReplacementSourcePort != 0 {
		n += 2
	}
	return n
}

// MarshalTo writes the fields to b.
func (f *IPAddressAndPortNumberReplacementFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.valid(true) {
		return ErrInvalidValue
	}
	n := f.MarshalLen()
	if len(b) < n {
		return io.ErrShortBuffer
	}
	f.appendTo(b[:0:n])
	return nil
}

func (f *IPAddressAndPortNumberReplacementFields) appendTo(b []byte) []byte {
	b = append(b, byte(f.Flags))
	if f.Flags&1 != 0 {
		b = append(b, f.DestinationIPv4.AsSlice()...)
	}
	if f.Flags&2 != 0 {
		b = append(b, f.DestinationIPv6.AsSlice()...)
	}
	if f.Flags&4 != 0 {
		b = addedPut16(b, f.DestinationPort)
	}
	if f.Flags&8 != 0 {
		b = append(b, f.SourceIPv4.AsSlice()...)
	}
	if f.Flags&16 != 0 {
		b = append(b, f.SourceIPv6.AsSlice()...)
	}
	if f.Flags&32 != 0 {
		b = addedPut16(b, f.SourcePort)
	}
	return b
}
