// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/gomaja-labs/go-pfcp/internal/wire"
)

// IEType is the sixteen-bit PFCP Information Element type code.
//
//go:generate go run ../internal/cmd/pfcpgen -target ie
//go:generate go run ../internal/testutil/registrygen
type IEType uint16

// IE represents an Information Element of PFCP messages.
type IE struct {
	// Type identifies the Information Element type.
	Type IEType
	// EnterpriseID is the vendor enterprise identifier.
	EnterpriseID uint16
	// Payload contains the raw value octets. Encoding ignores it whenever
	// ChildIEs is non-nil, even if ChildIEs is empty or Type is not grouped.
	Payload []byte
	// ChildIEs contains decoded or explicitly constructed grouped children.
	// A non-nil slice takes precedence over Payload during encoding.
	ChildIEs []*IE

	// err is set by a constructor whose arguments cannot be encoded. Marshal
	// and MarshalTo report it as an *EncodeError, so an invalid argument is
	// neither sent nor silently dropped from a message or grouped IE.
	err error
}

// newInvalidIE returns an IE of type t that cannot be encoded because of err.
func newInvalidIE(t IEType, err error) *IE {
	return &IE{Type: t, err: err}
}

// newInvalidFieldsIE returns an IE of type t whose fields failed to encode
// with err. Its error wraps ErrInvalidValue once, whether or not err does.
func newInvalidFieldsIE(t IEType, err error) *IE {
	if !errors.Is(err, ErrInvalidValue) {
		err = &safeError{
			msg:   ErrInvalidValue.Error() + ": " + diagnosticCause(err),
			cause: errors.Join(ErrInvalidValue, err),
		}
	}
	return newInvalidIE(t, err)
}

// Equal reports whether i and o encode to the same octets. The same pointer
// is always equal to itself. If either encoding fails, equality instead requires
// the same type, Enterprise ID, constructor error text, payload and child list.
// A nil IE is equal only to another nil IE. Equal makes IEs comparable with go-cmp
// despite the unexported constructor error.
func (i *IE) Equal(o *IE) bool {
	return i.equal(o, nil)
}

func (i *IE) equal(o *IE, seen map[[2]*IE]bool) bool {
	if i == o {
		return true
	}
	if i == nil || o == nil {
		return false
	}
	if i.validLeaf() && o.validLeaf() {
		return i.Type == o.Type && (!i.IsVendorSpecific() || i.EnterpriseID == o.EnterpriseID) && bytes.Equal(i.Payload, o.Payload)
	}
	a, errA := i.Marshal()
	b, errB := o.Marshal()
	if errA == nil && errB == nil {
		return bytes.Equal(a, b)
	}
	if errA == nil || errB == nil {
		return false
	}
	if i.Type != o.Type || i.EnterpriseID != o.EnterpriseID || !bytes.Equal(i.Payload, o.Payload) || len(i.ChildIEs) != len(o.ChildIEs) {
		return false
	}
	if (i.err == nil) != (o.err == nil) || i.err != nil && i.err.Error() != o.err.Error() {
		return false
	}
	// An invalid graph may contain cycles. Only the structural fallback
	// needs to remember pairs that are already being compared.
	if len(i.ChildIEs) > 0 {
		pair := [2]*IE{i, o}
		if seen[pair] {
			return true
		}
		if seen == nil {
			seen = make(map[[2]*IE]bool)
		}
		seen[pair] = true
	}
	for n, child := range i.ChildIEs {
		if !child.equal(o.ChildIEs[n], seen) {
			return false
		}
	}
	return true
}

func (i *IE) validLeaf() bool {
	if i.err != nil || i.ChildIEs != nil {
		return false
	}
	if i.IsVendorSpecific() {
		return len(i.Payload) <= 65533 && validateVendorType(i.Type, i.EnterpriseID) == nil
	}
	return len(i.Payload) <= 65535
}

// New creates an IE retaining data without copying it. For a vendor type
// (high bit set), encoding includes the struct's EnterpriseID, initially zero.
// New retains raw values without semantic validation. Encoding checks the
// current vendor EnterpriseID (TS 29.244 V20.2.0 clause 8.1.1).
func New(itype IEType, data []byte) *IE {
	i := &IE{
		Type:    itype,
		Payload: data,
	}

	return i
}

// NewVendorSpecificIE creates a vendor-specific IE. The type must have its
// high bit set, and eid must not be 10415 (TS 29.244 V20.2.0 clause 8.1.1).
// An invalid argument creates an IE whose encoding reports ErrInvalidValue.
func NewVendorSpecificIE(itype IEType, eid uint16, data []byte) *IE {
	if err := validateVendorType(itype, eid); err != nil {
		return newInvalidIE(itype, err)
	}

	i := &IE{
		Type:         itype,
		EnterpriseID: eid,
		Payload:      data,
	}

	return i
}

// NewGroupedIE creates a new grouped IE.
func NewGroupedIE(itype IEType, ies ...*IE) *IE {
	return newGroupedIE(itype, 0, ies...)
}

// NewVendorSpecificGroupedIE creates a vendor-specific grouped IE. The type
// must have its high bit set and eid must not be 10415; otherwise encoding
// reports ErrInvalidValue (TS 29.244 V20.2.0 clause 8.1.1).
func NewVendorSpecificGroupedIE(itype IEType, eid uint16, ies ...*IE) *IE {
	if err := validateVendorType(itype, eid); err != nil {
		return newInvalidIE(itype, err)
	}
	return newGroupedIE(itype, eid, ies...)
}

// NewUint8IE creates a new IE with uint8 value.
func NewUint8IE(itype IEType, v uint8) *IE {
	return newUint8ValIE(itype, v)
}

// NewUint16IE creates a new IE with uint16 value.
func NewUint16IE(itype IEType, v uint16) *IE {
	return newUint16ValIE(itype, v)
}

// NewUint32IE creates a new IE with uint32 value.
func NewUint32IE(itype IEType, v uint32) *IE {
	return newUint32ValIE(itype, v)
}

// NewUint64IE creates a new IE with uint64 value.
func NewUint64IE(itype IEType, v uint64) *IE {
	return newUint64ValIE(itype, v)
}

// NewStringIE creates a new IE with string value.
func NewStringIE(itype IEType, v string) *IE {
	return newStringIE(itype, v)
}

// NewFQDNIE creates a new IE with FQDN value.
func NewFQDNIE(itype IEType, v string) *IE {
	return newFQDNIE(itype, v)
}

// ValueAsUint8 returns the value of IE as uint8.
func (i *IE) ValueAsUint8() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.IsGrouped() {
		return 0, &InvalidTypeError{Type: i.Type}
	}
	if err := i.validateFixedValue(); err != nil {
		return 0, err
	}
	if len(i.Payload) < 1 {
		return 0, io.ErrUnexpectedEOF
	}

	return i.Payload[0], nil
}

// ValueAsUint16 returns the value of IE as uint16.
func (i *IE) ValueAsUint16() (uint16, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.IsGrouped() {
		return 0, &InvalidTypeError{Type: i.Type}
	}
	if err := i.validateFixedValue(); err != nil {
		return 0, err
	}
	if len(i.Payload) < 2 {
		return 0, io.ErrUnexpectedEOF
	}

	return binary.BigEndian.Uint16(i.Payload[0:2]), nil
}

// ValueAsUint32 returns the value of IE as uint32.
func (i *IE) ValueAsUint32() (uint32, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.IsGrouped() {
		return 0, &InvalidTypeError{Type: i.Type}
	}
	if err := i.validateFixedValue(); err != nil {
		return 0, err
	}
	if len(i.Payload) < 4 {
		return 0, io.ErrUnexpectedEOF
	}

	return binary.BigEndian.Uint32(i.Payload[0:4]), nil
}

// ValueAsUint64 returns the value of IE as uint64.
func (i *IE) ValueAsUint64() (uint64, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.IsGrouped() {
		return 0, &InvalidTypeError{Type: i.Type}
	}
	if err := i.validateFixedValue(); err != nil {
		return 0, err
	}
	if len(i.Payload) < 8 {
		return 0, io.ErrUnexpectedEOF
	}

	return binary.BigEndian.Uint64(i.Payload[0:8]), nil
}

// ValueAsString returns the value of IE as string.
func (i *IE) ValueAsString() (string, error) {
	if i == nil {
		return "", ErrIENotFound
	}

	if i.IsGrouped() {
		return "", &InvalidTypeError{Type: i.Type}
	}

	// TS 29.244 V20.2.0 clause 8.1.2 permits a null IE as a removal
	// instruction; it does not supply a string value.
	if len(i.Payload) == 0 {
		return "", io.ErrUnexpectedEOF
	}

	return string(i.Payload), nil
}

// ValueAsFQDN returns the value of IE as string, decoded as FQDN.
func (i *IE) ValueAsFQDN() (string, error) {
	if i == nil {
		return "", ErrIENotFound
	}

	if i.IsGrouped() {
		return "", &InvalidTypeError{Type: i.Type}
	}

	return decodeFQDNValue(i.Payload)
}

// ValueAsGrouped returns the value of IE as grouped IE.
//
// This method returns the ChildIEs field if it is already parsed.
// Otherwise, it parses the Payload field and returns the result.
//
// Any IE, including a vendor-specific IE, can be explicitly interpreted as a group.
// The type-specific grouped helpers use this same source of truth.
func (i *IE) ValueAsGrouped() ([]*IE, error) {
	return DecodeOptions{}.ValueAsGrouped(i)
}

// valueAs3GPPTimestamp uses era 1 for wire seconds below 2208988800, and
// era 0 otherwise. This selects the Unix window [1970-01-01, 2106-02-07T06:28:15Z].
// The wire carries no era, so earlier/later dates cannot be distinguished.
// RFC 5905 section 6; TS 29.244 V20.2.0 clause 8.2.65.
// It returns the value of IE as time.Time, in the format of
// timestamp IEs defined in 3GPP TS 29.244 as follows:
//
// "a UTC time. Octets 5 to 8 shall be encoded in the same format as the first four octets
// of the 64-bit timestamp format as defined in clause 6 of IETF RFC 5905 [12].
// NOTE: The encoding is defined as the time in seconds relative to 00:00:00 on 1 January 1900."
func (i *IE) valueAs3GPPTimestamp() (time.Time, error) {
	if i == nil {
		return time.Time{}, ErrIENotFound
	}

	if i.IsGrouped() {
		return time.Time{}, &InvalidTypeError{Type: i.Type}
	}
	if len(i.Payload) < 4 {
		return time.Time{}, io.ErrUnexpectedEOF
	}

	return time.Unix(int64(binary.BigEndian.Uint32(i.Payload[0:4])-2208988800), 0), nil
}

// maxGroupedDepth is the default decode limit and the encoding limit.
// TS 29.244 V20.2.0 clause 7 tables require at most four grouped levels.
const maxGroupedDepth = 16

// UnmarshalBinary decodes exactly one IE and owns all retained octets.
// A failed decode leaves the receiver unchanged.
func (i *IE) UnmarshalBinary(b []byte) error {
	if i == nil {
		return ErrIENotFound
	}
	v, err := (DecodeOptions{CopyInput: true}).Parse(b)
	if err != nil {
		return err
	}
	*i = *v
	return nil
}

// Marshal returns the complete IE encoding.
func (i *IE) Marshal() ([]byte, error) {
	length, err := i.checkedSize()
	if err != nil {
		return nil, err
	}
	b := make([]byte, length)
	i.writeIE(b)
	return b, nil
}

// MarshalTo returns ErrInvalidLength for an unrepresentable length and
// io.ErrShortBuffer for a short destination. Errors leave b unchanged.
// A leaf payload may overlap b. Grouped encoding requires storage disjoint
// from all child payloads.
func (i *IE) MarshalTo(b []byte) error {
	length, err := i.checkedSize()
	if err != nil {
		return err
	}
	if len(b) < length {
		return io.ErrShortBuffer
	}
	i.writeIE(b)
	return nil
}

// MarshalLen returns the encoded length, zero for nil, or just the four-octet
// header size for an invalid IE. Marshal and MarshalTo report the error.
func (i *IE) MarshalLen() int {
	if i == nil {
		return 0
	}
	n, err := i.checkedSize()
	if err != nil {
		return 4
	}
	return n
}

// checkedSize validates the entire graph before allocation or emission.
// Only ancestors are tracked, so siblings can share subtrees.
func (i *IE) checkedSize() (int, error) {
	size, err := i.sizeAt(make([]*IE, 0, maxGroupedDepth))
	if err != nil {
		var enc *EncodeError
		if errors.As(err, &enc) {
			enc.HasLocation = true
		}
	}
	return size, err
}

func (i *IE) sizeAt(path []*IE) (int, error) {
	if i == nil {
		return 0, ErrIENotFound
	}
	if i.err != nil {
		return 0, &EncodeError{Type: i.Type, Err: i.err}
	}
	// TS 29.244 V20.2.0 clause 8.1.1 includes Enterprise ID in Length.
	length := 0
	if i.IsVendorSpecific() {
		if err := validateVendorType(i.Type, i.EnterpriseID); err != nil {
			return 0, &EncodeError{Type: i.Type, Err: err}
		}
		length = 2
	}
	if i.ChildIEs == nil {
		if len(path) >= maxGroupedDepth && i.IsGrouped() {
			return 0, &EncodeError{Type: i.Type, Err: ErrNestingTooDeep}
		}
		if len(i.Payload) > 65535-length {
			return 0, &EncodeError{Type: i.Type, Err: ErrInvalidLength}
		}
		return 4 + length + len(i.Payload), nil
	}
	if slices.Contains(path, i) {
		return 0, &EncodeError{Type: i.Type, Err: fmt.Errorf("%w: cyclic grouped IE", ErrInvalidValue)}
	}
	if len(path) >= maxGroupedDepth {
		return 0, &EncodeError{Type: i.Type, Err: ErrNestingTooDeep}
	}
	path = append(path, i)
	for k, child := range i.ChildIEs {
		if child == nil {
			continue
		}
		n, err := child.sizeAt(path)
		if err != nil {
			return 0, childError(i.Type, i.ChildIEs[:k], 4+length, err)
		}
		length += n
		if length > 65535 {
			return 0, &EncodeError{Type: i.Type, Err: ErrInvalidLength}
		}
	}
	return 4 + length, nil
}

// writeIE follows a successful checkedSize pass. Fill Length on return so
// nested groups need no further sizing walks.
func (i *IE) writeIE(b []byte) int {
	offset := 4
	if i.IsVendorSpecific() {
		offset += 2
	}
	if i.ChildIEs == nil {
		// Move the payload before the header can overwrite its source.
		offset += copy(b[offset:], i.Payload)
	} else {
		offset += i.writeChildren(b[offset:])
	}
	binary.BigEndian.PutUint16(b, uint16(i.Type))
	if i.IsVendorSpecific() {
		binary.BigEndian.PutUint16(b[4:], i.EnterpriseID)
	}
	binary.BigEndian.PutUint16(b[2:4], uint16(offset-4))
	return offset
}

func (i *IE) writeChildren(b []byte) int {
	offset := 0
	for _, child := range i.ChildIEs {
		if child != nil {
			offset += child.writeIE(b[offset:])
		}
	}
	return offset
}

// IsVendorSpecific reports whether the high bit selects a vendor IE
// (TS 29.244 V20.2.0 clause 8.1.1).
func (i *IE) IsVendorSpecific() bool {
	return i != nil && i.Type&0x8000 != 0
}

func newUint8ValIE(t IEType, v uint8) *IE {
	return New(t, []byte{v})
}

func newUint16ValIE(t IEType, v uint16) *IE {
	i := New(t, make([]byte, 2))
	binary.BigEndian.PutUint16(i.Payload, v)
	return i
}

func newUint32ValIE(t IEType, v uint32) *IE {
	i := New(t, make([]byte, 4))
	binary.BigEndian.PutUint32(i.Payload, v)
	return i
}

func newUint64ValIE(t IEType, v uint64) *IE {
	i := New(t, make([]byte, 8))
	binary.BigEndian.PutUint64(i.Payload, v)
	return i
}

func newStringIE(t IEType, v string) *IE {
	return New(t, []byte(v))
}

func newFQDNIE(t IEType, v string) *IE {
	encoded := wire.EncodeFQDN(v)
	if encoded == nil {
		return newInvalidIE(t, invalidFQDN(v))
	}
	return New(t, encoded)
}

// invalidFQDN describes a name EncodeFQDN rejects (RFC 1035 clause 3.1:
// labels of 1 to 63 octets, 255 octets in total).
func invalidFQDN(v string) error {
	return &safeError{
		msg:   fmt.Sprintf("%s: invalid domain name (RFC 1035 clause 3.1), %d octets", ErrInvalidValue, len(v)),
		cause: ErrInvalidValue,
	}
}

func newGroupedIE(itype IEType, eid uint16, ies ...*IE) *IE {
	i := &IE{Type: itype, EnterpriseID: eid, ChildIEs: make([]*IE, 0, len(ies))}
	for _, child := range ies {
		if child != nil {
			i.ChildIEs = append(i.ChildIEs, child)
		}
	}
	return i
}

// new3GPPTimestampIE applies the era policy used by valueAs3GPPTimestamp.
// TS 29.244 V20.2.0 clause 8.2.65 and RFC 5905 section 6 specify seconds
// since 1900 modulo 2^32. With no era carried on the wire, this package chooses
// the Unix window [1970-01-01, 2106-02-07T06:28:15Z]. A time outside that
// window gives an IE whose Marshal reports ErrInvalidValue. The IE carries
// whole seconds; the fractional part is discarded.
func new3GPPTimestampIE(typ IEType, ts time.Time) *IE {
	seconds := ts.Unix()
	if seconds < 0 || seconds > 1<<32-1 {
		return newInvalidIE(typ, fmt.Errorf("%w: %s is outside 1970-01-01T00:00:00Z to 2106-02-07T06:28:15Z",
			ErrInvalidValue, ts.UTC().Format(time.RFC3339)))
	}
	return newUint32ValIE(typ, uint32(seconds+2208988800))
}

func decodeFQDNValue(payload []byte) (string, error) {
	name := wire.DecodeFQDN(payload)
	if name == "" && (len(payload) != 1 || payload[0] != 0) {
		return "", ErrMalformed
	}
	return name, nil
}

// payloadAtLeast enforces a value format's known minimum while retaining
// extension octets (TS 29.244 V20.2.0 clause 8.1.2).
func (i *IE) payloadAtLeast(length int) ([]byte, error) {
	if len(i.Payload) < length {
		return nil, io.ErrUnexpectedEOF
	}
	return i.Payload, nil
}

// validateVendorType follows TS 29.244 V20.2.0 clause 8.1.1.
func validateVendorType(typ IEType, eid uint16) error {
	if typ&0x8000 == 0 || eid == 10415 {
		return fmt.Errorf("%w: vendor IE requires a high-bit type and an Enterprise ID other than 10415", ErrInvalidValue)
	}
	return nil
}
