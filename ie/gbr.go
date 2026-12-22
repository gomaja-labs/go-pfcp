// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"

	"github.com/gomaja-labs/go-pfcp/internal/wire"
)

// NewGBR creates a new GBR IE.
func NewGBR(ul, dl uint64) *IE {
	// TS 29.244 V20.2.0 clause 8.2.9 uses two unsigned 40-bit rates.
	i := New(GBR, make([]byte, 10))
	if wire.PutUint40(i.Payload[:5], ul) != nil || wire.PutUint40(i.Payload[5:], dl) != nil {
		return newInvalidIE(GBR, ErrInvalidValue)
	}
	return i
}

// GBR returns GBR in []byte if the type of IE matches.
func (i *IE) GBR() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case GBR:
		if len(i.Payload) < 10 {
			return nil, io.ErrUnexpectedEOF
		}

		return i.Payload, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// GBRUL returns GBRUL in uint64 if the type of IE matches.
func (i *IE) GBRUL() (uint64, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.GBR()
	if err != nil {
		return 0, err
	}
	return wire.Uint40To64(v[0:5])
}

// GBRDL returns GBRDL in uint64 if the type of IE matches.
func (i *IE) GBRDL() (uint64, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.GBR()
	if err != nil {
		return 0, err
	}
	return wire.Uint40To64(v[5:10])
}
