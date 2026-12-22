// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
)

// Node-ID Type definitions.
const (
	nodeIDIPv4 uint8 = iota
	nodeIDIPv6
	nodeIDOther
)

// NewFQCSID creates a new FQCSID IE.
func NewFQCSID(nodeAddr string, nodeType uint8, csIDs ...uint16) *IE {
	// TS 29.244 V20.2.0 clause 8.2.43: Node Type follows the advertised CSIDs.
	if nodeType > 5 || len(csIDs) > 15 {
		return newInvalidIE(FQCSID, ErrInvalidValue)
	}
	var (
		nid   []byte
		ntype uint8
	)
	ip := net.ParseIP(nodeAddr)
	if ip == nil {
		var err error
		nid, err = hex.DecodeString(nodeAddr)
		if err != nil {
			return newInvalidIE(FQCSID, ErrInvalidValue)
		}
		if len(nid) != 4 {
			return newInvalidIE(FQCSID, ErrInvalidValue)
		}
		ntype = nodeIDOther
	} else if v4 := ip.To4(); v4 != nil {
		nid = v4
		ntype = nodeIDIPv4
	} else {
		nid = ip
		ntype = nodeIDIPv6
	}

	if len(csIDs) == 0 && (ntype != nodeIDIPv4 || binary.BigEndian.Uint32(nid) != 0) {
		return newInvalidIE(FQCSID, ErrInvalidValue)
	}
	i := New(FQCSID, make([]byte, 2+len(nid)+len(csIDs)*2))
	i.Payload[0] = ((ntype << 4) & 0xf0) | uint8(len(csIDs)&0x0f)

	offset := len(nid) + 1
	copy(i.Payload[1:offset], nid)
	for n, csid := range csIDs {
		binary.BigEndian.PutUint16(i.Payload[offset+n*2:offset+n*2+2], csid)
	}
	i.Payload[len(i.Payload)-1] = nodeType
	return i
}

// FQCSID returns FQCSID in []byte if the type of IE matches.
func (i *IE) FQCSID() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	if i.Type != FQCSID {
		return nil, &InvalidTypeError{Type: i.Type}
	}
	if _, err := i.CSIDs(); err != nil {
		return nil, err
	}

	return i.Payload, nil
}

// NodeIDType returns the FQ-CSID node address type.
func (i *IE) NodeIDType() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}
	if i.Type != FQCSID {
		return 0, &InvalidTypeError{Type: i.Type}
	}
	if len(i.Payload) == 0 {
		return 0, io.ErrUnexpectedEOF
	}
	typ := i.Payload[0] >> 4
	// TS 29.244 V20.2.0 clause 8.2.43 requires a zero identity for removal.
	if i.Payload[0]&15 == 0 {
		if typ != nodeIDIPv4 {
			return 0, &DecodeError{Type: FQCSID, Err: ErrInvalidValue}
		}
		if len(i.Payload) < 5 {
			return 0, io.ErrUnexpectedEOF
		}
		if binary.BigEndian.Uint32(i.Payload[1:5]) != 0 {
			return 0, &DecodeError{Type: FQCSID, Err: ErrInvalidValue}
		}
	}
	return typ, nil
}

// NodeAddress returns the encoded node address.
func (i *IE) NodeAddress() ([]byte, error) {
	typ, err := i.NodeIDType()
	if err != nil {
		return nil, err
	}
	size := 4
	switch typ {
	case nodeIDIPv4, nodeIDOther:
	case nodeIDIPv6:
		size = 16
	default:
		return nil, ErrMalformed
	}
	if len(i.Payload) < 1+size {
		return nil, io.ErrUnexpectedEOF
	}
	return i.Payload[1 : 1+size], nil
}

// CSIDs returns the advertised connection set identifiers.
func (i *IE) CSIDs() ([]uint16, error) {
	addr, err := i.NodeAddress()
	if err != nil {
		return nil, err
	}
	offset := 1 + len(addr)
	count := int(i.Payload[0] & 15)
	if len(i.Payload) < offset+2*count+1 {
		return nil, io.ErrUnexpectedEOF
	}
	csids := make([]uint16, count)
	for n := range csids {
		csids[n] = binary.BigEndian.Uint16(i.Payload[offset : offset+2])
		offset += 2
	}
	return csids, nil
}

// FQCSIDNodeType returns the trailing Node Type, excluding its spare bits.
// TS 29.244 V20.2.0 clause 8.2.43, Table 8.2.43-2.
func (i *IE) FQCSIDNodeType() (uint8, error) {
	addr, err := i.NodeAddress()
	if err != nil {
		return 0, err
	}
	offset := 1 + len(addr) + 2*int(i.Payload[0]&15)
	if len(i.Payload) <= offset {
		return 0, io.ErrUnexpectedEOF
	}
	return i.Payload[offset] & 15, nil
}
