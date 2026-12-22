package ie

import (
	"io"
	"time"
)

// ThresholdFlags identifies the supplied thresholds in clause 8.2.196.
type ThresholdFlags uint8

const (
	// ThresholdRTT selects RTT.
	ThresholdRTT ThresholdFlags = 1
	// ThresholdPLR selects PLR.
	ThresholdPLR ThresholdFlags = 2
)

// ThresholdsFields is the structured value of Thresholds.
// TS 29.244 V20.2.0 clause 8.2.196.
type ThresholdsFields struct {
	// Flags contains the presence and option bits.
	Flags ThresholdFlags
	// RTT is the round-trip time threshold.
	RTT time.Duration
	// PacketLossRate is the packet loss rate threshold.
	PacketLossRate uint8
}

// NewThresholds creates a Thresholds IE from its fields.
// TS 29.244 V20.2.0 clause 8.2.196.
func NewThresholds(fields ThresholdsFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(Thresholds, b, err)
}

// Thresholds returns the structured Thresholds value.
// TS 29.244 V20.2.0 clauses 8.2.196 and 8.1.2.
func (i *IE) Thresholds() (*ThresholdsFields, error) {
	b, err := addedValuePayload(i, Thresholds, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseThresholdsFields(b)
	if err != nil {
		return nil, &DecodeError{Type: Thresholds, Err: err}
	}
	return f, nil
}

// ParseThresholdsFields decodes the known fields; unknown extension octets are ignored.
// TS 29.244 V20.2.0 clauses 8.2.196 and 8.1.2.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseThresholdsFields(b []byte) (*ThresholdsFields, error) {
	f := &ThresholdsFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *ThresholdsFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp ThresholdsFields
	r := &addedReader{b: b}
	tmp.Flags = ThresholdFlags(r.u8() & 3)
	if tmp.Flags&ThresholdRTT != 0 {
		tmp.RTT = time.Duration(r.u16()) * time.Millisecond
	}
	if tmp.Flags&ThresholdPLR != 0 {
		tmp.PacketLossRate = r.u8()
		if tmp.PacketLossRate > 100 {
			tmp.PacketLossRate = 0
		}
	}
	if r.err != nil {
		return r.err
	}

	if !tmp.valid() {
		return ErrInvalidValue
	}
	*f = tmp
	return nil
}

func (f *ThresholdsFields) valid() bool {
	return f.Flags >= 1 && f.Flags <= 3 && durationFits(f.RTT, time.Millisecond, 65535) && f.PacketLossRate <= 100 && (f.Flags&ThresholdRTT != 0 || f.RTT == 0) && (f.Flags&ThresholdPLR != 0 || f.PacketLossRate == 0)
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *ThresholdsFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid() {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *ThresholdsFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	n := 1
	if f.Flags&ThresholdRTT != 0 {
		n += 2
	}
	if f.Flags&ThresholdPLR != 0 {
		n++
	}
	return n
}

// MarshalTo writes the fields to b.
func (f *ThresholdsFields) MarshalTo(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	if !f.valid() {
		return ErrInvalidValue
	}
	n := f.MarshalLen()
	if len(b) < n {
		return io.ErrShortBuffer
	}
	f.appendTo(b[:0:n])
	return nil
}

func (f *ThresholdsFields) appendTo(b []byte) []byte {
	b = append(b, byte(f.Flags))
	if f.Flags&ThresholdRTT != 0 {
		b = addedPut16(b, uint16(f.RTT/time.Millisecond))
	}
	if f.Flags&ThresholdPLR != 0 {
		b = append(b, f.PacketLossRate)
	}
	return b
}
