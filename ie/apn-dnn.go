// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"strings"

	"github.com/gomaja-labs/go-pfcp/internal/wire"
)

// NewAPNDNN creates a new APNDNN IE.
func NewAPNDNN(apn string) *IE {
	// TS 29.244 V20.2.0 clause 8.2.117 and TS 23.003 clause 9.1
	// require both network and operator identifiers.
	b := wire.EncodeStrictFQDN(apn)
	if b == nil || !strings.Contains(apn, ".") {
		return newInvalidIE(APNDNN, invalidFQDN(apn))
	}
	return New(APNDNN, b)
}

// APNDNN returns APNDNN in string if the type of IE matches.
func (i *IE) APNDNN() (string, error) {
	if i == nil {
		return "", ErrIENotFound
	}

	if i.Type != APNDNN {
		return "", &InvalidTypeError{Type: i.Type}
	}

	name := wire.DecodeStrictFQDN(i.Payload)
	if !strings.Contains(name, ".") {
		return "", ErrMalformed
	}
	return name, nil
}

// MustAPNDNN returns APNDNN in string, ignoring errors.
// This should only be used if it is assured to have the value.
func (i *IE) MustAPNDNN() string {
	if i == nil {
		return ""
	}

	v, _ := i.APNDNN()
	return v
}
