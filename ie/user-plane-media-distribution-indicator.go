package ie

// NewUserPlaneMediaDistributionIndicator creates IE 413 for a usage report.
// TS 29.244 V20.2.0 clause 8.2.289, octet 5 bit 1.
func NewUserPlaneMediaDistributionIndicator(enabled bool) *IE {
	var flags uint8
	if enabled {
		flags = 1
	}
	return newUint8ValIE(UserPlaneMediaDistributionIndicator, flags)
}

// UserPlaneMediaDistributionIndicator reports whether the usage covers media distribution traffic.
func (i *IE) UserPlaneMediaDistributionIndicator() (bool, error) {
	b, err := addedValuePayload(i, UserPlaneMediaDistributionIndicator, 1, false)
	if err != nil {
		return false, err
	}
	return b[0]&1 != 0, nil
}

// HasUPMDI reports whether the User Plane Media Distribution Indicator bit is set.
func (i *IE) HasUPMDI() bool { return payloadFlag(i, UserPlaneMediaDistributionIndicator, 0, 1) }
