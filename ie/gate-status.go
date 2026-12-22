// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// GateStatus definitions.
const (
	// GateStatusOpen selects Open.
	GateStatusOpen uint8 = 0
	// GateStatusClosed selects Closed.
	GateStatusClosed uint8 = 1
)

// NewGateStatus creates a new GateStatus IE.
func NewGateStatus(ul, dl uint8) *IE {
	// TS 29.244 V20.2.0 Tables 8.2.7-1 and 8.2.7-2.
	if ul > GateStatusClosed || dl > GateStatusClosed {
		return newInvalidIE(GateStatus, ErrInvalidValue)
	}
	return newUint8ValIE(GateStatus, (ul<<2)|dl)
}

// GateStatus returns GateStatus in uint8 if the type of IE matches.
func (i *IE) GateStatus() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case GateStatus:
		v, err := i.ValueAsUint8()
		if err != nil {
			return 0, err
		}
		// TS 29.244 V20.2.0 Tables 8.2.7-1 and 8.2.7-2 map both reserved values to closed.
		v &= 0x0f
		ul, dl := min(v>>2, GateStatusClosed), min(v&3, GateStatusClosed)
		return ul<<2 | dl, nil
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// GateStatusUL returns GateStatusUL in uint8 if the type of IE matches.
func (i *IE) GateStatusUL() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.GateStatus()
	if err != nil {
		return 0, err
	}

	return (v >> 2) & 0x03, nil
}

// GateStatusDL returns GateStatusDL in uint8 if the type of IE matches.
func (i *IE) GateStatusDL() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	v, err := i.GateStatus()
	if err != nil {
		return 0, err
	}

	return v & 0x03, nil
}

// GateStatusULDL returns GateStatusUL and GateStatusDL in uint8 if the type of IE matches.
func (i *IE) GateStatusULDL() (uint8, uint8, error) {
	if i == nil {
		return 0, 0, ErrIENotFound
	}

	v, err := i.GateStatus()
	if err != nil {
		return 0, 0, err
	}

	return (v >> 2) & 0x03, v & 0x03, nil
}
