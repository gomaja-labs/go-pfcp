// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

// NewVolumeMeasurement creates a new VolumeMeasurement IE.
func NewVolumeMeasurement(flags uint8, tvol, uvol, dvol, tpkt, upkt, dpkt uint64) *IE {
	fields := NewVolumeMeasurementFields(flags, tvol, uvol, dvol, tpkt, upkt, dpkt)

	b, err := fields.Marshal()
	if err != nil {
		return newInvalidFieldsIE(VolumeMeasurement, err)
	}

	return New(VolumeMeasurement, b)
}

// VolumeMeasurement returns VolumeMeasurement in structured format if the type of IE matches.
func (i *IE) VolumeMeasurement() (*VolumeMeasurementFields, error) {
	if i == nil {
		return nil, ErrIENotFound
	}

	switch i.Type {
	case VolumeMeasurement:
		fields, err := ParseVolumeMeasurementFields(i.Payload)
		if err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, &InvalidTypeError{Type: i.Type}
	}
}

// VolumeMeasurementFields represents a fields contained in VolumeMeasurement IE.
type VolumeMeasurementFields struct {
	// Flags contains the presence and option bits.
	Flags uint8
	// TotalVolume is the total volume.
	TotalVolume uint64
	// UplinkVolume is the uplink volume.
	UplinkVolume uint64
	// DownlinkVolume is the downlink volume.
	DownlinkVolume uint64
	// TotalNumberOfPackets is the total number of packets.
	TotalNumberOfPackets uint64
	// UplinkNumberOfPackets is the uplink number of packets.
	UplinkNumberOfPackets uint64
	// DownlinkNumberOfPackets is the downlink number of packets.
	DownlinkNumberOfPackets uint64
}

// NewVolumeMeasurementFields creates a new NewVolumeMeasurementFields.
func NewVolumeMeasurementFields(flags uint8, tvol, uvol, dvol, tpkt, upkt, dpkt uint64) *VolumeMeasurementFields {
	return &VolumeMeasurementFields{
		Flags:                   flags,
		TotalVolume:             tvol,
		UplinkVolume:            uvol,
		DownlinkVolume:          dvol,
		TotalNumberOfPackets:    tpkt,
		UplinkNumberOfPackets:   upkt,
		DownlinkNumberOfPackets: dpkt,
	}
}

// HasDLNOP reports whether DLNOP flag is set.
func (f *VolumeMeasurementFields) HasDLNOP() bool {
	if f == nil {
		return false
	}

	return has6thBit(f.Flags)
}

// SetDLNOPFlag sets DLNOP flag in VolumeMeasurement.
func (f *VolumeMeasurementFields) SetDLNOPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x20
}

// HasULNOP reports whether ULNOP flag is set.
func (f *VolumeMeasurementFields) HasULNOP() bool {
	if f == nil {
		return false
	}

	return has5thBit(f.Flags)
}

// SetULNOPFlag sets ULNOP flag in VolumeMeasurement.
func (f *VolumeMeasurementFields) SetULNOPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x10
}

// HasTONOP reports whether TONOP flag is set.
func (f *VolumeMeasurementFields) HasTONOP() bool {
	if f == nil {
		return false
	}

	return has4thBit(f.Flags)
}

// SetTONOPFlag sets TONOP flag in VolumeMeasurement.
func (f *VolumeMeasurementFields) SetTONOPFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x08
}

// HasDLVOL reports whether DLVOL flag is set.
func (f *VolumeMeasurementFields) HasDLVOL() bool {
	if f == nil {
		return false
	}

	return has3rdBit(f.Flags)
}

// SetDLVOLFlag sets DLVOL flag in VolumeMeasurement.
func (f *VolumeMeasurementFields) SetDLVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x04
}

// HasULVOL reports whether ULVOL flag is set.
func (f *VolumeMeasurementFields) HasULVOL() bool {
	if f == nil {
		return false
	}

	return has2ndBit(f.Flags)
}

// SetULVOLFlag sets ULVOL flag in VolumeMeasurement.
func (f *VolumeMeasurementFields) SetULVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x02
}

// HasTOVOL reports whether TOVOL flag is set.
func (f *VolumeMeasurementFields) HasTOVOL() bool {
	if f == nil {
		return false
	}

	return has1stBit(f.Flags)
}

// SetTOVOLFlag sets TOVOL flag in VolumeMeasurement.
func (f *VolumeMeasurementFields) SetTOVOLFlag() {
	if f == nil {
		return
	}

	f.Flags |= 0x01
}

// ParseVolumeMeasurementFields parses b into VolumeMeasurementFields.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseVolumeMeasurementFields(b []byte) (*VolumeMeasurementFields, error) {
	f := &VolumeMeasurementFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary decodes the selected fields in TS 29.244 V20.2.0 clause 8.2.44.
// The decoded fields retain no references to b.
func (f *VolumeMeasurementFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp VolumeMeasurementFields
	flags, err := decodeSelected(b, &tmp.TotalVolume, &tmp.UplinkVolume, &tmp.DownlinkVolume, &tmp.TotalNumberOfPackets, &tmp.UplinkNumberOfPackets, &tmp.DownlinkNumberOfPackets)
	if err != nil {
		return err
	}
	tmp.Flags = flags
	*f = tmp
	return nil
}

// Marshal returns the serialized bytes of VolumeMeasurementFields.
func (f *VolumeMeasurementFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}

	return marshalSelected(f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume, f.TotalNumberOfPackets, f.UplinkNumberOfPackets, f.DownlinkNumberOfPackets)
}

// MarshalTo writes the encoded fields to b.
func (f *VolumeMeasurementFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	return encodeSelected(b, f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume, f.TotalNumberOfPackets, f.UplinkNumberOfPackets, f.DownlinkNumberOfPackets)
}

// MarshalLen returns field length in integer.
func (f *VolumeMeasurementFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	return selectedLen(f.Flags, f.TotalVolume, f.UplinkVolume, f.DownlinkVolume, f.TotalNumberOfPackets, f.UplinkNumberOfPackets, f.DownlinkNumberOfPackets)
}
