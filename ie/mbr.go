// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"

	"github.com/gomaja-labs/go-pfcp/internal/wire"
)

// NewMBR creates a new MBR IE.
func NewMBR(ul, dl uint64) *IE {
	// TS 29.244 V20.2.0 clause 8.2.8 uses two unsigned 40-bit rates.
	i := New(MBR, make([]byte, 10))
	if wire.PutUint40(i.Payload[:5], ul) != nil || wire.PutUint40(i.Payload[5:], dl) != nil {
		return newInvalidIE(MBR, ErrInvalidValue)
	}
	return i
}

// MBR returns MBR in []byte if the type of IE matches.
func (i *IE) MBR() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case MBR:
		if len(i.Payload) < 10 {
			return nil, io.ErrUnexpectedEOF
		}

		return i.Payload, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// MBRUL returns MBRUL in uint64 if the type of IE matches.
func (i *IE) MBRUL() (uint64, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.MBR()
	if err != nil {
		return 0, err
	}
	return wire.Uint40To64(v[0:5])
}

// MBRDL returns MBRDL in uint64 if the type of IE matches.
func (i *IE) MBRDL() (uint64, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.MBR()
	if err != nil {
		return 0, err
	}
	return wire.Uint40To64(v[5:10])
}
