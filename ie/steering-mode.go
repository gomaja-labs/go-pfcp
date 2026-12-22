// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// SteeringMode definitions.
const (
	// SteeringModeActiveStandby selects Active Standby.
	SteeringModeActiveStandby uint8 = 0
	// SteeringModeSmallestDelay selects Smallest Delay.
	SteeringModeSmallestDelay uint8 = 1
	// SteeringModeLoadBalancing selects Load Balancing.
	SteeringModeLoadBalancing uint8 = 2
	// SteeringModePriorityBased selects Priority Based.
	SteeringModePriorityBased uint8 = 3
)

// NewSteeringMode creates a new SteeringMode IE.
func NewSteeringMode(mode uint8) *IE {
	if mode > 4 {
		return newInvalidIE(SteeringMode, ErrInvalidValue)
	}
	return newUint8ValIE(SteeringMode, mode)
}

// SteeringMode returns SteeringMode in uint8 if the type of IE matches.
func (i *IE) SteeringMode() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	switch i.Type {
	case SteeringMode:
		return i.valueAsUint8Masked(0x0f)
	default:
		return 0, &InvalidTypeError{Type: i.Type}
	}
}

// TS 29.244 V20.2.0 Table 8.2.125-1.
const (
	// SteeringModeRedundant selects Redundant.
	SteeringModeRedundant uint8 = 4
)
