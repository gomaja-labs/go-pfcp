// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewSubsequentVolumeThreshold creates a new SubsequentVolumeThreshold IE.
func NewSubsequentVolumeThreshold(flags uint8, tvol, uvol, dvol uint64) *IE {
	fields := NewSubsequentVolumeThresholdFields(flags, tvol, uvol, dvol)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(SubsequentVolumeThreshold, err)
	}

	return New(SubsequentVolumeThreshold, b)
}

// SubsequentVolumeThreshold returns SubsequentVolumeThreshold in structured format if the type of IE matches.
func (i *IE) SubsequentVolumeThreshold() (*SubsequentVolumeThresholdFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case SubsequentVolumeThreshold:
		fields, err := ParseSubsequentVolumeThresholdFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// SubsequentVolumeThresholdFields represents a fields contained in SubsequentVolumeThreshold IE.
type SubsequentVolumeThresholdFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// TotalVolume is the total volume.
	TotalVolume uint64
	// UplinkVolume is the uplink volume.
	UplinkVolume uint64
	// DownlinkVolume is the downlink volume.
	DownlinkVolume uint64
}

// NewSubsequentVolumeThresholdFields creates a new NewSubsequentVolumeThresholdFields.
func NewSubsequentVolumeThresholdFields(flags uint8, tvol, uvol, dvol uint64) *SubsequentVolumeThresholdFields {
	return &SubsequentVolumeThresholdFields{
		Flags:          flags,
		TotalVolume:    tvol,
		UplinkVolume:   uvol,
		DownlinkVolume: dvol,
	}
}

// HasDLVOL reports whether DLVOL flag is set.
func (f *SubsequentVolumeThresholdFields) HasDLVOL() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetDLVOLFlag sets DLVOL flag in SubsequentVolumeThreshold.
func (f *SubsequentVolumeThresholdFields) SetDLVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasULVOL reports whether ULVOL flag is set.
func (f *SubsequentVolumeThresholdFields) HasULVOL() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetULVOLFlag sets ULVOL flag in SubsequentVolumeThreshold.
func (f *SubsequentVolumeThresholdFields) SetULVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasTOVOL reports whether TOVOL flag is set.
func (f *SubsequentVolumeThresholdFields) HasTOVOL() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetTOVOLFlag sets TOVOL flag in SubsequentVolumeThreshold.
func (f *SubsequentVolumeThresholdFields) SetTOVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseSubsequentVolumeThresholdFields parses b into SubsequentVolumeThresholdFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseSubsequentVolumeThresholdFields(b []byte) (*SubsequentVolumeThresholdFields, error) {
	f := &SubsequentVolumeThresholdFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary decodes the selected fields in TS 29.244 V20.2.0 clause 8.2.16.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *SubsequentVolumeThresholdFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp SubsequentVolumeThresholdFields
	flags, err := decodeSelected(b, &tmp.TotalVolume, &tmp.UplinkVolume, &tmp.DownlinkVolume)
	if err != nil {
		return err
	}
	tmp.Flags = flags
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of SubsequentVolumeThresholdFields.
func (f *SubsequentVolumeThresholdFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	b := make([]byte, f.MarshalLen())
	if err := f.MarshalTo(b); err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalTo writes the encoded fields to b.
func (f *SubsequentVolumeThresholdFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	return encodeSelected(b, f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}

// MarshalLen returns field length in integer.
func (f *SubsequentVolumeThresholdFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return selectedLen(f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}
