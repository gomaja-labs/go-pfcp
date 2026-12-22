package ie

// TS 29.244 V20.2.0 figure 8.2.287-1, octet 5.
const (
	// MediaDistributionControlMDFEI enables media distribution for the session.
	MediaDistributionControlMDFEI uint8 = 0x01
	// MediaDistributionControlMDFAI requests the media distribution functionality address.
	MediaDistributionControlMDFAI uint8 = 0x02
	mediaDistributionControlMask        = MediaDistributionControlMDFEI | MediaDistributionControlMDFAI
)

// NewMediaDistributionControlInformation creates IE 411. Spare bits fail encoding.
func NewMediaDistributionControlInformation(flags uint8) *IE {
	if flags&^mediaDistributionControlMask != 0 {
		return newInvalidIE(MediaDistributionControlInformation, ErrInvalidValue)
	}
	return newUint8ValIE(MediaDistributionControlInformation, flags)
}

// MediaDistributionControlInformation returns the two control flags, ignoring extensions.
func (i *IE) MediaDistributionControlInformation() (uint8, error) {
	b, err := addedValuePayload(i, MediaDistributionControlInformation, 1, false)
	if err != nil {
		return 0, err
	}
	return b[0] & mediaDistributionControlMask, nil
}

// HasMDFEI reports whether media distribution is enabled.
func (i *IE) HasMDFEI() bool {
	return payloadFlag(i, MediaDistributionControlInformation, 0, MediaDistributionControlMDFEI)
}

// HasMDFAI reports whether the functionality address was requested.
func (i *IE) HasMDFAI() bool {
	return payloadFlag(i, MediaDistributionControlInformation, 0, MediaDistributionControlMDFAI)
}
