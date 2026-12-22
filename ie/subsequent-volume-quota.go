// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewSubsequentVolumeQuota creates a new SubsequentVolumeQuota IE.
func NewSubsequentVolumeQuota(flags uint8, tvol, uvol, dvol uint64) *IE {
	fields := NewSubsequentVolumeQuotaFields(flags, tvol, uvol, dvol)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(SubsequentVolumeQuota, err)
	}

	return New(SubsequentVolumeQuota, b)
}

// SubsequentVolumeQuota returns SubsequentVolumeQuota in structured format if the type of IE matches.
func (i *IE) SubsequentVolumeQuota() (*SubsequentVolumeQuotaFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case SubsequentVolumeQuota:
		fields, err := ParseSubsequentVolumeQuotaFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// SubsequentVolumeQuotaFields represents a fields contained in SubsequentVolumeQuota IE.
type SubsequentVolumeQuotaFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// TotalVolume is the total volume.
	TotalVolume uint64
	// UplinkVolume is the uplink volume.
	UplinkVolume uint64
	// DownlinkVolume is the downlink volume.
	DownlinkVolume uint64
}

// NewSubsequentVolumeQuotaFields creates a new NewSubsequentVolumeQuotaFields.
func NewSubsequentVolumeQuotaFields(flags uint8, tvol, uvol, dvol uint64) *SubsequentVolumeQuotaFields {
	return &SubsequentVolumeQuotaFields{
		Flags:          flags,
		TotalVolume:    tvol,
		UplinkVolume:   uvol,
		DownlinkVolume: dvol,
	}
}

// HasDLVOL reports whether DLVOL flag is set.
func (f *SubsequentVolumeQuotaFields) HasDLVOL() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetDLVOLFlag sets DLVOL flag in SubsequentVolumeQuota.
func (f *SubsequentVolumeQuotaFields) SetDLVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasULVOL reports whether ULVOL flag is set.
func (f *SubsequentVolumeQuotaFields) HasULVOL() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetULVOLFlag sets ULVOL flag in SubsequentVolumeQuota.
func (f *SubsequentVolumeQuotaFields) SetULVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasTOVOL reports whether TOVOL flag is set.
func (f *SubsequentVolumeQuotaFields) HasTOVOL() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetTOVOLFlag sets TOVOL flag in SubsequentVolumeQuota.
func (f *SubsequentVolumeQuotaFields) SetTOVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseSubsequentVolumeQuotaFields parses b into SubsequentVolumeQuotaFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseSubsequentVolumeQuotaFields(b []byte) (*SubsequentVolumeQuotaFields, error) {
	f := &SubsequentVolumeQuotaFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary decodes the selected fields in TS 29.244 V20.2.0 clause 8.2.86.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *SubsequentVolumeQuotaFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp SubsequentVolumeQuotaFields
	flags, err := decodeSelected(b, &tmp.TotalVolume, &tmp.UplinkVolume, &tmp.DownlinkVolume)
	if err != nil {
		return err
	}
	tmp.Flags = flags
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of SubsequentVolumeQuotaFields.
func (f *SubsequentVolumeQuotaFields) Marshal() ([]byte, error) {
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
func (f *SubsequentVolumeQuotaFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	return encodeSelected(b, f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}

// MarshalLen returns field length in integer.
func (f *SubsequentVolumeQuotaFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return selectedLen(f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume)
}
