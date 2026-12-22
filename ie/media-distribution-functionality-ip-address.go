package ie

import (
	"io"
	"net/netip"
)

// TS 29.244 V20.2.0 figure 8.2.288-1, octet 5.
const (
	// MediaDistributionFunctionalityIPAddressV6 selects the IPv6 address.
	MediaDistributionFunctionalityIPAddressV6 uint8 = 0x01
	// MediaDistributionFunctionalityIPAddressV4 selects the IPv4 address.
	MediaDistributionFunctionalityIPAddressV4 uint8 = 0x02
	mediaDistributionAddressMask                    = MediaDistributionFunctionalityIPAddressV4 | MediaDistributionFunctionalityIPAddressV6
)

// MediaDistributionFunctionalityIPAddressFields holds one or both addresses
// in TS 29.244 V20.2.0 clause 8.2.288. Unselected addresses must be zero values.
type MediaDistributionFunctionalityIPAddressFields struct {
	// Flags selects the address families present.
	Flags uint8
	// IPv4Address precedes IPv6Address when both are present.
	IPv4Address netip.Addr
	// IPv6Address holds the selected IPv6 address.
	IPv6Address netip.Addr
}

// NewMediaDistributionFunctionalityIPAddress creates IE 412 from the selected addresses.
func NewMediaDistributionFunctionalityIPAddress(fields MediaDistributionFunctionalityIPAddressFields) *IE {
	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(MediaDistributionFunctionalityIPAddress, err)
	}
	return New(MediaDistributionFunctionalityIPAddress, b)
}

// MediaDistributionFunctionalityIPAddress returns the selected addresses.
func (i *IE) MediaDistributionFunctionalityIPAddress() (*MediaDistributionFunctionalityIPAddressFields, error) {
	b, err := addedValuePayload(i, MediaDistributionFunctionalityIPAddress, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseMediaDistributionFunctionalityIPAddressFields(b)
	if err != nil {
		return nil, &DecodeError{Type: i.Type, Err: err}
	}
	return f, nil
}

// ParseMediaDistributionFunctionalityIPAddressFields decodes IE 412's value.
// The returned addresses do not borrow b.
func ParseMediaDistributionFunctionalityIPAddressFields(b []byte) (*MediaDistributionFunctionalityIPAddressFields, error) {
	var f MediaDistributionFunctionalityIPAddressFields
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return &f, nil
}

// UnmarshalBinary decodes IPv4 before IPv6, ignoring spare bits and extensions.
// It retains no references to b and leaves the receiver unchanged on error.
func (f *MediaDistributionFunctionalityIPAddressFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if len(b) == 0 {
		return io.ErrUnexpectedEOF
	}
	next := MediaDistributionFunctionalityIPAddressFields{Flags: b[0] & mediaDistributionAddressMask}
	if next.Flags == 0 {
		return ErrInvalidValue
	}
	r := addedReader{b: b[1:]}
	if next.Flags&MediaDistributionFunctionalityIPAddressV4 != 0 {
		next.IPv4Address = r.ip(4)
	}
	if next.Flags&MediaDistributionFunctionalityIPAddressV6 != 0 {
		next.IPv6Address = r.ip(16)
	}
	if r.err != nil {
		return r.err
	}
	*f = next
	return nil
}

// Marshal encodes the address flags and selected addresses.
func (f *MediaDistributionFunctionalityIPAddressFields) Marshal() ([]byte, error) {
	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalLen returns the size selected by Flags, or zero for a nil receiver.
func (f *MediaDistributionFunctionalityIPAddressFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	n := 1
	if f.Flags&MediaDistributionFunctionalityIPAddressV4 != 0 {
		n += 4
	}
	if f.Flags&MediaDistributionFunctionalityIPAddressV6 != 0 {
		n += 16
	}
	return n
}

// MarshalTo writes the value in TS 29.244 V20.2.0 figure 8.2.288-1 order.
// Invalid fields and short buffers leave b unchanged.
func (f *MediaDistributionFunctionalityIPAddressFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if f.Flags == 0 || f.Flags&^mediaDistributionAddressMask != 0 {
		return ErrInvalidValue
	}
	v4 := f.Flags&MediaDistributionFunctionalityIPAddressV4 != 0
	v6 := f.Flags&MediaDistributionFunctionalityIPAddressV6 != 0
	if v4 && !addedAddressValid(f.IPv4Address, 32, true) || !v4 && f.IPv4Address != (netip.Addr{}) {
		return ErrInvalidValue
	}
	if v6 && !addedAddressValid(f.IPv6Address, 128, true) || !v6 && f.IPv6Address != (netip.Addr{}) {
		return ErrInvalidValue
	}
	if len(b) < f.MarshalLen() {
		return io.ErrShortBuffer
	}
	b[0] = f.Flags
	b = b[1:]
	if v4 {
		a := f.IPv4Address.As4()
		copy(b, a[:])
		b = b[4:]
	}
	if v6 {
		a := f.IPv6Address.As16()
		copy(b, a[:])
	}
	return nil
}
