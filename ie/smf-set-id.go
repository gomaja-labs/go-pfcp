// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"io"

	"github.com/gomaja-labs/go-pfcp/internal/wire"
)

// NewSMFSetID creates a new SMFSetID IE.
func NewSMFSetID(id string) *IE {
	// TS 29.244 V20.2.0 clause 8.2.131 places a spare octet before the name.
	encoded := wire.EncodeStrictFQDN(id)
	if encoded == nil {
		return newInvalidIE(SMFSetID, invalidFQDN(id))
	}
	return New(SMFSetID, append([]byte{0}, encoded...))
}

// SMFSetID returns SMFSetID in string if the type of IE matches.
func (i *IE) SMFSetID() (string, error) {
	if i == nil {
		return "", ErrIENotFound
	}

	if i.Type != SMFSetID {
		return "", &InvalidTypeError{Type: i.Type}
	}

	if len(i.Payload) < 2 {
		return "", io.ErrUnexpectedEOF
	}
	name := wire.DecodeStrictFQDN(i.Payload[1:])
	if name == "" {
		return "", ErrMalformed
	}
	return name, nil
}
