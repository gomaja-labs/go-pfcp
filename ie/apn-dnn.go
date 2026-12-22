// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import "github.com/gomaja-labs/go-pfcp/internal/wire"

// NewAPNDNN creates an APNDNN IE from a full APN or DNN, for example
// internet.mnc012.mcc345.gprs. TS 29.244 V20.2.0 §8.2.117 requires both
// identifiers even in 5GS. A network identifier alone is insufficient.
// TS 23.003 V20.2.0 §§9A, 9.1–9.1.2 limit the encoded name to 100 octets
// and its network identifier to 63. Operator aliases must identify a PLMN,
// which the caller must verify. A numeric mnc or mcc label requires the
// default operator format. Only nid followed by 11 hex digits immediately
// before that pair is interpreted as an SNPN identifier (§12.7.1).
func NewAPNDNN(apn string) *IE {
	b := wire.EncodeAPNDNN(apn)
	if b == nil {
		return newInvalidIE(APNDNN, ErrInvalidValue)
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

	name := wire.DecodeAPNDNN(i.Payload)
	if name == "" {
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
