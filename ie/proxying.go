// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewProxying creates a new Proxying IE.
// TS 29.244 V20.2.0 clause 8.2.97.
func NewProxying(arp, ins bool) *IE {
	return newUint8ValIE(Proxying, flagBit(arp, 1)|flagBit(ins, 2))
}

// Proxying returns Proxying in uint8 if the type of IE matches.
func (i *IE) Proxying() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case Proxying:
		return i.valueAsUint8Masked(0x03)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// HasINS reports whether an IE has INS bit.
func (i *IE) HasINS() bool {
	if i == nil {
		return false
	}

	v, err := i.Proxying()
	if err != nil {
		return false
	}

	return has2ndBit(v)
}

// HasARP reports whether an IE has ARP bit.
func (i *IE) HasARP() bool {
	if i == nil {
		return false
	}

	v, err := i.Proxying()
	if err != nil {
		return false
	}

	return has1stBit(v)
}
