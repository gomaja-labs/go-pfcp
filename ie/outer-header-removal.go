// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import "io"

// NewOuterHeaderRemoval creates a new OuterHeaderRemoval IE.
// TS 29.244 V20.2.0 clause 8.2.64.
func NewOuterHeaderRemoval(desc uint8) *IE {
	if desc > 8 {
		return newInvalidIE(OuterHeaderRemoval, ErrInvalidValue)
	}
	return newUint8ValIE(OuterHeaderRemoval, desc)
}

// NewOuterHeaderRemovalWithExtHeaderDeletion includes the optional deletion octet.
// Use NewOuterHeaderRemoval when no headers are to be deleted
// (TS 29.244 V20.2.0 clause 8.2.64).
func NewOuterHeaderRemovalWithExtHeaderDeletion(desc, ext uint8) *IE {
	if desc > 8 || ext == 0 || ext&^1 != 0 {
		return newInvalidIE(OuterHeaderRemoval, ErrInvalidValue)
	}
	return New(OuterHeaderRemoval, []byte{desc, ext})
}

// OuterHeaderRemoval returns OuterHeaderRemoval in []byte if the type of IE matches.
func (i *IE) OuterHeaderRemoval() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case OuterHeaderRemoval:
		if len(i.Payload) < 1 {
			return nil, io.ErrUnexpectedEOF
		}

		return i.Payload, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// OuterHeaderRemovalDescription returns OuterHeaderRemovalDescription in uint8 if the type of IE matches.
func (i *IE) OuterHeaderRemovalDescription() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.OuterHeaderRemoval()
	if err != nil {
		return 0, err
	}

	// TS 29.244 V20.2.0 clause 8.2.64, Note 7.
	if v[0] > 8 {
		return 0, &DecodeError{Type: OuterHeaderRemoval, Err: ErrInvalidValue}
	}
	return v[0], nil
}

// GTPExtensionHeaderDeletion returns the deletion bit, or ErrIENotFound
// when the optional octet is absent.
func (i *IE) GTPExtensionHeaderDeletion() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.OuterHeaderRemoval()
	if err != nil {
		return 0, err
	}

	if len(v) < 2 {
		return 0, ErrIENotFound
	}
	return v[1] & 1, nil
}
