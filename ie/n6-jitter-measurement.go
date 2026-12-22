package ie

import (
	"io"
	"time"
)

// N6JitterMeasurementFlags identifies the downlink fields in clause 8.2.222.
type N6JitterMeasurementFlags uint8

// N6JitterDL selects DL.
const N6JitterDL N6JitterMeasurementFlags = 1

// N6JitterMeasurementFields is the structured value of N6 Jitter Measurement.
// TS 29.244 V20.2.0 clause 8.2.222.
type N6JitterMeasurementFields struct {
	// Flags contains the presence and option bits.
	Flags N6JitterMeasurementFlags
	// DLPeriodicity is the downlink periodicity.
	DLPeriodicity time.Duration
	// LowerDLJitter is the lower downlink jitter.
	LowerDLJitter time.Duration
	// HigherDLJitter is the higher downlink jitter.
	HigherDLJitter time.Duration
}

// NewN6JitterMeasurement creates a N6 Jitter Measurement IE from its fields.
// TS 29.244 V20.2.0 clause 8.2.222.
func NewN6JitterMeasurement(fields N6JitterMeasurementFields) *IE {
	b, err := fields.Marshal()
	return addedFieldsIE(N6JitterMeasurement, b, err)
}

// N6JitterMeasurement returns the structured N6 Jitter Measurement value.
// TS 29.244 V20.2.0 clauses 8.2.222 and 8.1.2.
func (i *IE) N6JitterMeasurement() (*N6JitterMeasurementFields, error) {
	b, err := addedValuePayload(i, N6JitterMeasurement, 1, false)
	if err != nil {
		return nil, err
	}
	f, err := ParseN6JitterMeasurementFields(b)
	if err != nil {
		return nil, &DecodeError{Type: N6JitterMeasurement, Err: err}
	}
	return f, nil
}

// ParseN6JitterMeasurementFields decodes the known fields; unknown extension octets are ignored.
// TS 29.244 V20.2.0 clauses 8.2.222 and 8.1.2.
// Decoding may borrow b; keep b unchanged while the result is in use.
func ParseN6JitterMeasurementFields(b []byte) (*N6JitterMeasurementFields, error) {
	f := &N6JitterMeasurementFields{}
	if err := f.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return f, nil
}

// UnmarshalBinary replaces the fields only after successful decoding.
// Decoding may borrow b; keep b unchanged while the result is in use.
func (f *N6JitterMeasurementFields) UnmarshalBinary(b []byte) error {
	if f == nil {
		return ErrIENotFound
	}
	var tmp N6JitterMeasurementFields
	r := &addedReader{b: b}
	tmp.Flags = N6JitterMeasurementFlags(r.u8() & 1)
	if tmp.Flags&N6JitterDL != 0 {
		tmp.DLPeriodicity = time.Duration(r.u32()) * time.Millisecond
		tmp.LowerDLJitter = time.Duration(int32(r.u32())) * time.Millisecond
		tmp.HigherDLJitter = time.Duration(int32(r.u32())) * time.Millisecond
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

func (f *N6JitterMeasurementFields) valid() bool {
	return f.Flags&^1 == 0 && durationFits(f.DLPeriodicity, time.Millisecond, 0xffffffff) && addedSignedMilliseconds(f.LowerDLJitter) && addedSignedMilliseconds(f.HigherDLJitter) && (f.Flags&N6JitterDL != 0 || (f.DLPeriodicity == 0 && f.LowerDLJitter == 0 && f.HigherDLJitter == 0))
}

// Marshal encodes the known fields with spare bits set to zero.
func (f *N6JitterMeasurementFields) Marshal() ([]byte, error) {
	if f == nil {
		return nil, ErrIENotFound
	}
	if !f.valid() {
		return nil, ErrInvalidValue
	}
	return f.appendTo(make([]byte, 0, f.MarshalLen())), nil
}

// MarshalLen returns the encoded size without encoding the fields.
func (f *N6JitterMeasurementFields) MarshalLen() int {
	if f == nil {
		return 0
	}
	if f.Flags&N6JitterDL != 0 {
		return 13
	}
	return 1
}

// MarshalTo writes the fields to b.
func (f *N6JitterMeasurementFields) MarshalTo(b []byte) error {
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

func (f *N6JitterMeasurementFields) appendTo(b []byte) []byte {
	b = append(b, byte(f.Flags))
	if f.Flags&N6JitterDL != 0 {
		b = addedPut32(b, uint32(f.DLPeriodicity/time.Millisecond))
		b = addedPut32(b, uint32(int32(f.LowerDLJitter/time.Millisecond)))
		b = addedPut32(b, uint32(int32(f.HigherDLJitter/time.Millisecond)))
	}
	return b
}
func addedSignedMilliseconds(v time.Duration) bool {
	return v%time.Millisecond == 0 && v/time.Millisecond >= -0x80000000 && v/time.Millisecond <= 0x7fffffff
}
