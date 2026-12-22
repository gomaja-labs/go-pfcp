package ie

import (
	"io"
	"net/netip"
)

// MulticastTransportInformationFields is the structured value of Multicast Transport Information.
// TS 29.244 V20.2.0 clause 8.2.207.
type MulticastTransportInformationFields struct {
	// CommonTEID is the common teid.
	CommonTEID uint32
	// MulticastAddress is the multicast address.
	MulticastAddress netip.Addr
	// SourceAddress is the source address.
	SourceAddress netip.Addr
}

// NewMulticastTransportInformation creates a Multicast Transport Information IE from its fields.
// TS 29.244 V20.2.0 clause 8.2.207.
func NewMulticastTransportInformation(fields MulticastTransportInformationFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(MulticastTransportInformation, b, err)
}

// MulticastTransportInformation returns the structured Multicast Transport Information value.
// TS 29.244 V20.2.0 clauses 8.2.207 and 8.1.2.
func (i *IE) MulticastTransportInformation() (*MulticastTransportInformationFields, error) {
	b, err := addedValuePayload(i, MulticastTransportInformation, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseMulticastTransportInformationFields(b)
	if err != nil {
		return nil, &DecodeError{Type: MulticastTransportInformation, Err: err}
	}
	return f, nil
}

// ParseMulticastTransportInformationFields decodes the known fields; unknown extension octets are ignored.
// TS 29.244 V20.2.0 clauses 8.2.207 and 8.1.2.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseMulticastTransportInformationFields(b []byte) (*MulticastTransportInformationFields, error) {
	f := &MulticastTransportInformationFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *MulticastTransportInformationFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp MulticastTransportInformationFields
	r := &addedReader{b: b}
	_ = r.u8()
	tmp.CommonTEID = r.u32()
	tmp.MulticastAddress, tmp.SourceAddress = addedReadSSM(r)
	if r.err != nil {
		return r.err
	}

	if !tmp.valid(false) {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

func (f *MulticastTransportInformationFields) valid(send bool) bool {
	return addedSSMValid(f.MulticastAddress, f.SourceAddress, send)
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *MulticastTransportInformationFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid(true) {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *MulticastTransportInformationFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return 7 + (f.MulticastAddress.BitLen()+f.SourceAddress.BitLen())/8
}

// MarshalTo writes the fields to b.
func (f *MulticastTransportInformationFields) MarshalTo(b []byte) error {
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

func (f *MulticastTransportInformationFields) appendTo(b []byte) []byte {
	b = addedPut32(append(b, 0), f.CommonTEID)
	b = addedAppendSSM(b, f.MulticastAddress, f.SourceAddress)
	return b
}

// addedSSMValid follows TS 29.244 V20.2.0 clause 8.2.207.
// The binary-address send policy does not restrict received mapped addresses.
func addedSSMValid(dst, src netip.Addr, send bool) bool {
	return (!send || !dst.Is4In6() && !src.Is4In6()) && dst.IsValid() && src.IsValid() && dst.Zone() == "" && src.Zone() == "" && dst.IsMulticast() && !src.IsMulticast()
}
func addedAppendSSM(b []byte, dst, src netip.Addr) []byte {
	for _, a := range []netip.Addr{dst, src} {
		tag := byte(4)
		if a.Is6() {
			tag = 0x50
		}
		b = append(b, tag)
		b = append(b, a.AsSlice()...)
	}
	return b
}
func addedReadSSM(r *addedReader) (netip.Addr, netip.Addr) {
	read := func() netip.Addr {
		tag := r.u8()
		switch tag {
		case 4:
			return r.ip(4)
		case 0x50:
			return r.ip(16)
		default:
			if r.err == nil {
				r.err = ErrInvalidValue
			}
			return netip.Addr{}
		}
	}
	dst := read()
	return dst, read()
}
