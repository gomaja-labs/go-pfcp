// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewVolumeThreshold creates a new VolumeThreshold IE.
func NewVolumeThreshold(flags uint8, tvol, uvol, dvol uint64) *IE {
	fields := NewVolumeThresholdFields(flags, tvol, uvol, dvol)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(VolumeThreshold, err)
	}

	return New(VolumeThreshold, b)
}

// VolumeThreshold returns VolumeThreshold in structured format if the type of IE matches.
func (i *IE) VolumeThreshold() (*VolumeThresholdFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case VolumeThreshold:
		f, err := ParseVolumeThresholdFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return f, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// VolumeThresholdFields represents a fields contained in VolumeThreshold IE.
type VolumeThresholdFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// TotalVolume is the total volume.
	TotalVolume uint64
	// UplinkVolume is the uplink volume.
	UplinkVolume uint64
	// DownlinkVolume is the downlink volume.
	DownlinkVolume uint64
}

// NewVolumeThresholdFields creates a new NewVolumeThresholdFields.
func NewVolumeThresholdFields(flags uint8, tvol, uvol, dvol uint64) *VolumeThresholdFields {
	return &VolumeThresholdFields{
		Flags:          flags,
		TotalVolume:    tvol,
		UplinkVolume:   uvol,
		DownlinkVolume: dvol,
	}
}

// HasDLVOL reports whether DLVOL flag is set.
func (f *VolumeThresholdFields) HasDLVOL() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetDLVOLFlag sets DLVOL flag in VolumeThreshold.
func (f *VolumeThresholdFields) SetDLVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasULVOL reports whether ULVOL flag is set.
func (f *VolumeThresholdFields) HasULVOL() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetULVOLFlag sets ULVOL flag in VolumeThreshold.
func (f *VolumeThresholdFields) SetULVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasTOVOL reports whether TOVOL flag is set.
func (f *VolumeThresholdFields) HasTOVOL() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetTOVOLFlag sets TOVOL flag in VolumeThreshold.
func (f *VolumeThresholdFields) SetTOVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseVolumeThresholdFields parses b into VolumeThresholdFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseVolumeThresholdFields(b []byte) (*VolumeThresholdFields, error) {
	f := &VolumeThresholdFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary decodes the selected fields in TS 29.244 V20.2.0 clause 8.2.13.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *VolumeThresholdFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp VolumeThresholdFields
	flags, err := decodeSelected(b, &tmp.TotalVolume, &tmp.UplinkVolume, &tmp.DownlinkVolume)
	if err != nil {
		return err
	}
	tmp.Flags = flags
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of VolumeThresholdFields.
func (f *VolumeThresholdFields) Marshal() ([]byte, error) {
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
func (f *VolumeThresholdFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	return encodeSelected(b, f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}

// MarshalLen returns field length in integer.
func (f *VolumeThresholdFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return selectedLen(f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}
