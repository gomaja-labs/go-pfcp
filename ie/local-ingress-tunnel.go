package ie

import (
	"io"
	"net/netip"
)

// LocalIngressTunnelFlags identifies the tunnel allocation and family in clause 8.2.209.
type LocalIngressTunnelFlags uint8

const (
	// LocalIngressV4 marks the presence of an IPv4 address.
	LocalIngressV4 LocalIngressTunnelFlags = 1
	// LocalIngressV6 marks the presence of an IPv6 address.
	LocalIngressV6 LocalIngressTunnelFlags = 2
	// LocalIngressCH selects CH.
	LocalIngressCH LocalIngressTunnelFlags = 4
)

// LocalIngressTunnelFields is the structured value of Local Ingress Tunnel.
// TS 29.244 V20.2.0 clause 8.2.209.
type LocalIngressTunnelFields struct {
	// Flags contains the presence and option bits.
	Flags LocalIngressTunnelFlags
	// Port is the port.
	Port uint16
	// Address is the address.
	Address netip.Addr
}

// NewLocalIngressTunnel creates a Local Ingress Tunnel IE from its fields.
// TS 29.244 V20.2.0 clause 8.2.209.
func NewLocalIngressTunnel(fields LocalIngressTunnelFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(LocalIngressTunnel, b, err)
}

// LocalIngressTunnel returns the structured Local Ingress Tunnel value.
// TS 29.244 V20.2.0 clauses 8.2.209 and 8.1.2.
func (i *IE) LocalIngressTunnel() (*LocalIngressTunnelFields, error) {
	b, err := addedValuePayload(i, LocalIngressTunnel, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseLocalIngressTunnelFields(b)
	if err != nil {
		return nil, &DecodeError{Type: LocalIngressTunnel, Err: err}
	}
	return f, nil
}

// ParseLocalIngressTunnelFields decodes the known fields; unknown extension octets are ignored.
// TS 29.244 V20.2.0 clauses 8.2.209 and 8.1.2.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseLocalIngressTunnelFields(b []byte) (*LocalIngressTunnelFields, error) {
	f := &LocalIngressTunnelFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *LocalIngressTunnelFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp LocalIngressTunnelFields
	r := &addedReader{b: b}
	tmp.Flags = LocalIngressTunnelFlags(r.u8() & 7)
	if tmp.Flags&LocalIngressCH == 0 {
		tmp.Port = r.u16()
		if tmp.Flags&LocalIngressV4 != 0 {
			tmp.Address = r.ip(4)
		} else if tmp.Flags&LocalIngressV6 != 0 {
			tmp.Address = r.ip(16)
		}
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

func (f *LocalIngressTunnelFields) valid(send bool) bool {
	return f.Flags&^7 == 0 && (f.Flags&3 == 1 || f.Flags&3 == 2) &&
		((f.Flags&LocalIngressCH != 0 && f.Port == 0 && !f.Address.IsValid()) || (f.Flags&LocalIngressCH == 0 &&
			((f.Flags&LocalIngressV4 != 0 && addedAddressValid(f.Address, 32, send)) || (f.Flags&LocalIngressV6 != 0 && addedAddressValid(f.Address, 128, send)))))
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *LocalIngressTunnelFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid(true) {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *LocalIngressTunnelFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	if f.Flags&LocalIngressCH != 0 {
		return 1
	}
	return 3 + f.Address.BitLen()/8
}

// MarshalTo writes the fields to b.
func (f *LocalIngressTunnelFields) MarshalTo(b []byte) error {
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

func (f *LocalIngressTunnelFields) appendTo(b []byte) []byte {
	b = append(b, byte(f.Flags))
	if f.Flags&LocalIngressCH == 0 {
		b = addedPut16(b, f.Port)
		b = append(b, f.Address.AsSlice()...)
	}
	return b
}
