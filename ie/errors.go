// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Error definitions.
var (
	// ErrInvalidLength reports an IE length inconsistent with its framing or value format.
	ErrInvalidLength = errors.New("length value is invalid")

	// ErrInvalidType reports an inappropriate IE type.
	ErrInvalidType = errors.New("invalid type")
	// ErrIENotFound reports an absent IE, including a nil receiver.
	ErrIENotFound = errors.New("IE not found")

	// ErrMalformed reports a malformed IE value.
	ErrMalformed = errors.New("malformed IE")

	// ErrInvalidValue reports a negative decode limit or invalid constructor argument,
	// such as a malformed domain name or a time outside the 3GPP timestamp
	// window. The constructor still returns an IE; Marshal reports the error.
	ErrInvalidValue = errors.New("value cannot be encoded")

	// ErrNestingTooDeep reports grouped IEs nested deeper than any structure
	// TS 29.244 defines; the decoder stops there instead of following them.
	ErrNestingTooDeep = errors.New("grouped IEs are nested too deeply")
)

// safeError keeps rejected input out of diagnostics while preserving causes.
type safeError struct {
	msg   string
	cause error
}

// Error returns only the public classification.
func (e *safeError) Error() string { return e.msg }

// Unwrap retains the original error for errors.Is and errors.As.
func (e *safeError) Unwrap() error { return e.cause }

func invalidIdentity(msg string, cause error) error {
	return &safeError{msg: msg, cause: errors.Join(ErrInvalidValue, cause)}
}

// DecodeError identifies the IE whose declared value could not be decoded.
// It unwraps to the underlying error, including io.ErrUnexpectedEOF and
// ErrInvalidLength. Incomplete headers and declared values beyond the available
// octets wrap both ErrInvalidLength and io.ErrUnexpectedEOF (clause 7.6.7).
// A value helper requiring more value octets returns io.ErrUnexpectedEOF without
// ErrInvalidLength (clause 7.6.8).
// TS 29.244 V20.2.0 clauses 7.6.3 and 7.6.7 require the offending IE type
// when an invalid IE length is reported.
type DecodeError struct {
	// Type is the innermost IE whose header or value could not be decoded.
	// An incomplete header carries its type when two octets are available;
	// otherwise TypeUnknown is true, with enclosing groups retained in Path.
	Type IEType
	// TypeUnknown reports that fewer than two type octets were available.
	// Type has no meaning when TypeUnknown is true.
	TypeUnknown bool
	// Path lists enclosing grouped types, outermost first; it excludes Type.
	Path []IEType
	// Offset counts octets from the start of the input or containing message.
	Offset int
	// Occurrence counts preceding siblings of this type, starting at zero.
	Occurrence int
	// HasLocation distinguishes the first IE at offset zero from an unknown location.
	HasLocation bool
	// Err is the underlying failure, never another DecodeError.
	Err error
}

// Error describes the IE and the underlying decoding failure.
func (e *DecodeError) Error() string {
	if e == nil {
		return "<nil>"
	}

	return describeError("decode", e.Type, e.TypeUnknown, e.Path, e.Offset, e.Occurrence, e.HasLocation, e.Err)
}

func describeError(op string, typ IEType, unknown bool, path []IEType, offset, occurrence int, located bool, err error) string {
	var text strings.Builder
	text.WriteString(op)
	text.WriteString(" IE ")
	if unknown {
		text.WriteString("(type unknown)")
	} else {
		fmt.Fprintf(&text, "%d (%s)", typ, typ)
	}
	if located {
		fmt.Fprintf(&text, " at offset %d (occurrence %d)", offset, occurrence)
	}
	if len(path) > 0 {
		text.WriteString(" in groups [")
		for n, t := range path {
			if n > 0 {
				text.WriteByte(' ')
			}
			fmt.Fprintf(&text, "%s(%d)", t, t)
		}
		text.WriteByte(']')
	}
	text.WriteString(": ")
	text.WriteString(diagnosticCause(err))
	return text.String()
}

// Err is public and may contain a cycle, a typed nil or sensitive text.
// Only render known causes directly.
//
//nolint:errorlint // errors.Is and errors.As would traverse untrusted, possibly cyclic chains.
func diagnosticCause(err error) string {
	switch err {
	case nil:
		return "<nil>"
	case ErrInvalidLength, ErrInvalidType, ErrIENotFound, ErrMalformed, ErrInvalidValue,
		ErrNestingTooDeep, ErrLimitExceeded, io.ErrUnexpectedEOF, io.ErrShortBuffer:
		return err.Error()
	}
	if safe, ok := err.(*safeError); ok && safe != nil {
		return safe.msg
	}
	return "invalid IE"
}

// Unwrap returns the underlying decoding failure.
func (e *DecodeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// IEType returns the offending IE type, or zero for a nil receiver or unknown type.
func (e *DecodeError) IEType() IEType {
	if e == nil || e.TypeUnknown {
		return 0
	}
	return e.Type
}

// EncodeError identifies the IE that could not be encoded. It unwraps to the
// underlying error, such as ErrInvalidValue for an argument a constructor could
// not encode.
type EncodeError struct {
	// Type identifies the IE that could not be encoded.
	Type IEType
	// Path lists enclosing grouped types, outermost first.
	Path []IEType
	// Offset counts octets from the start of the input or containing message.
	Offset int
	// Occurrence counts preceding siblings of this type, starting at zero.
	Occurrence int
	// HasLocation distinguishes the first IE at offset zero from an unknown location.
	HasLocation bool
	// Err is the underlying failure.
	Err error
}

// Error describes the IE and the underlying encoding failure.
func (e *EncodeError) Error() string {
	if e == nil {
		return "<nil>"
	}

	return describeError("encode", e.Type, false, e.Path, e.Offset, e.Occurrence, e.HasLocation, e.Err)
}

// Unwrap returns the underlying encoding failure.
func (e *EncodeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// IEType returns the offending IE type, or zero for a nil receiver.
func (e *EncodeError) IEType() IEType {
	if e == nil {
		return 0
	}
	return e.Type
}

// InvalidTypeError indicates the type of IE is invalid.
type InvalidTypeError struct {
	// Type is the unexpected IE type.
	Type IEType
}

// Error returns message with the invalid type given.
func (e *InvalidTypeError) Error() string {
	if e == nil {
		return "<nil>"
	}

	return fmt.Sprintf("got invalid type: %d (%s)", e.Type, e.Type)
}

// InvalidNodeIDError indicates the NodeID value is invalid.
type InvalidNodeIDError struct {
	// ID is the unsupported Node ID kind.
	ID uint8
}

// Error returns message with the invalid NodeID given.
func (e *InvalidNodeIDError) Error() string {
	if e == nil {
		return "<nil>"
	}

	return fmt.Sprintf("got invalid NodeID: %d", e.ID)
}

// ErrLimitExceeded reports exhaustion of a configured decode budget.
var ErrLimitExceeded = errors.New("PFCP decode limit exceeded")

// LimitError identifies the first item beyond a decode budget.
type LimitError struct {
	// Resource names the exhausted budget.
	Resource string
	// Limit is the maximum permitted value.
	Limit int
	// Type is the offending IE type, or zero for a frame limit.
	Type IEType
	// Path lists enclosing grouped types, outermost first.
	Path []IEType
}

// Error describes the exhausted budget without including payload bytes.
func (e *LimitError) Error() string {
	if e == nil {
		return "<nil>"
	}
	text := fmt.Sprintf("%s: %s (limit %d)", ErrLimitExceeded, e.Resource, e.Limit)
	if e.Resource != "frame count" {
		text += fmt.Sprintf(" at IE %d (%s)", e.Type, e.Type)
		if len(e.Path) > 0 {
			text += fmt.Sprintf(" in groups %v", e.Path)
		}
	}
	return text
}

// Unwrap returns ErrLimitExceeded, or nil for a nil receiver.
func (e *LimitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return ErrLimitExceeded
}

// Is also matches ErrNestingTooDeep for grouped depth failures.
func (e *LimitError) Is(target error) bool {
	return e != nil && e.Resource == "grouped depth" && target == ErrNestingTooDeep
}

// childError adds the parent and its preceding wire bytes to an error
// created by the current sizing pass. No sibling counting on success.
func childError(parent IEType, prior []*IE, offset int, err error) error {
	var e *EncodeError
	if !errors.As(err, &e) {
		return err
	}
	if len(e.Path) == 0 {
		e.Occurrence = occurrence(prior, e.Type)
	}
	e.Path = append([]IEType{parent}, e.Path...)
	e.Offset += offset
	e.HasLocation = true
	return e
}
