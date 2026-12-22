// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"encoding/binary"
	"fmt"
	"io"
)

// NewAdditionalUsageReportsCount encodes a known 15-bit count, including zero.
// TS 29.244 V20.2.0 clause 8.2.91.
func NewAdditionalUsageReportsCount(n uint16) *IE {
	if n > 0x7fff {
		return newInvalidIE(AdditionalUsageReportsInformation, ErrInvalidValue)
	}
	return newUint16ValIE(AdditionalUsageReportsInformation, n)
}

// NewAdditionalUsageReportsIndication signals further reports without a count.
func NewAdditionalUsageReportsIndication() *IE {
	return newUint16ValIE(AdditionalUsageReportsInformation, 0x8000)
}

// AdditionalUsageReportsValue holds a count or an indication that reports will
// follow. The zero value represents a known count of zero.
type AdditionalUsageReportsValue struct{ word uint16 }

// Count returns the number of additional reports, or (0, false) for AURI.
func (v AdditionalUsageReportsValue) Count() (n uint16, known bool) {
	if v.HasAURI() {
		return 0, false
	}
	return v.word, true
}

// HasAURI reports whether the additional usage reports indication is set.
func (v AdditionalUsageReportsValue) HasAURI() bool { return v.word&0x8000 != 0 }

// String returns "AURI" or the known report count.
func (v AdditionalUsageReportsValue) String() string {
	if v.HasAURI() {
		return "AURI"
	}
	return fmt.Sprintf("count=%d", v.word)
}

// AdditionalUsageReportsInformation decodes the first two octets. TS 29.244
// V20.2.0 clause 8.2.91 requires receivers to ignore the count when AURI is set.
func (i *IE) AdditionalUsageReportsInformation() (AdditionalUsageReportsValue, error) {
	var zero AdditionalUsageReportsValue
	if i == nil {
		return zero, ErrIENotFound
	}
	if i.Type != AdditionalUsageReportsInformation {
		return zero, &InvalidTypeError{Type: i.Type}
	}
	if i.err != nil {
		return zero, i.err
	}
	if len(i.Payload) < 2 {
		return zero, &DecodeError{Type: i.Type, Err: io.ErrUnexpectedEOF}
	}
	word := binary.BigEndian.Uint16(i.Payload[:2])
	if word&0x8000 != 0 {
		word = 0x8000
	}
	return AdditionalUsageReportsValue{word: word}, nil
}
