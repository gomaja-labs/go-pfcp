// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewVolumeQuota creates a new VolumeQuota IE.
func NewVolumeQuota(flags uint8, tvol, uvol, dvol uint64) *IE {
	fields := NewVolumeQuotaFields(flags, tvol, uvol, dvol)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(VolumeQuota, err)
	}

	return New(VolumeQuota, b)
}

// VolumeQuota returns VolumeQuota in structured format if the type of IE matches.
func (i *IE) VolumeQuota() (*VolumeQuotaFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case VolumeQuota:
		f, err := ParseVolumeQuotaFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return f, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// VolumeQuotaFields represents a fields contained in VolumeQuota IE.
type VolumeQuotaFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// TotalVolume is the total volume.
	TotalVolume uint64
	// UplinkVolume is the uplink volume.
	UplinkVolume uint64
	// DownlinkVolume is the downlink volume.
	DownlinkVolume uint64
}

// NewVolumeQuotaFields creates a new NewVolumeQuotaFields.
func NewVolumeQuotaFields(flags uint8, tvol, uvol, dvol uint64) *VolumeQuotaFields {
	return &VolumeQuotaFields{
		Flags:          flags,
		TotalVolume:    tvol,
		UplinkVolume:   uvol,
		DownlinkVolume: dvol,
	}
}

// HasDLVOL reports whether DLVOL flag is set.
func (f *VolumeQuotaFields) HasDLVOL() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetDLVOLFlag sets DLVOL flag in VolumeQuota.
func (f *VolumeQuotaFields) SetDLVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasULVOL reports whether ULVOL flag is set.
func (f *VolumeQuotaFields) HasULVOL() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetULVOLFlag sets ULVOL flag in VolumeQuota.
func (f *VolumeQuotaFields) SetULVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasTOVOL reports whether TOVOL flag is set.
func (f *VolumeQuotaFields) HasTOVOL() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetTOVOLFlag sets TOVOL flag in VolumeQuota.
func (f *VolumeQuotaFields) SetTOVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseVolumeQuotaFields parses b into VolumeQuotaFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseVolumeQuotaFields(b []byte) (*VolumeQuotaFields, error) {
	f := &VolumeQuotaFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary decodes the selected fields in TS 29.244 V20.2.0 clause 8.2.50.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *VolumeQuotaFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp VolumeQuotaFields
	flags, err := decodeSelected(b, &tmp.TotalVolume, &tmp.UplinkVolume, &tmp.DownlinkVolume)
	if err != nil {
		return err
	}
	tmp.Flags = flags
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of VolumeQuotaFields.
func (f *VolumeQuotaFields) Marshal() ([]byte, error) {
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
func (f *VolumeQuotaFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	return encodeSelected(b, f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}

// MarshalLen returns field length in integer.
func (f *VolumeQuotaFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return selectedLen(f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}
