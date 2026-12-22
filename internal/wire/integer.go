// Package wire encodes PFCP integers and uncompressed domain names.
package wire

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	MaxUint24 = 0xffffff
	MaxUint40 = 0xffffffffff
)

var errOverflow = errors.New("wire: integer out of range")

// Uint24To32 reads exactly three big-endian octets.
func Uint24To32(b []byte) (uint32, error) {
	if len(b) != 3 {
		return 0, errors.New("wire: expected three octets")
	}
	return uint32(b[0])<<16 | uint32(binary.BigEndian.Uint16(b[1:])), nil
}

// PutUint24 writes a checked 24-bit integer to the first three octets.
func PutUint24(b []byte, n uint32) error {
	if n > MaxUint24 {
		return errOverflow
	}
	if len(b) < 3 {
		return io.ErrShortBuffer
	}
	b[0] = byte(n >> 16)
	binary.BigEndian.PutUint16(b[1:], uint16(n))
	return nil
}

// Uint32To24 returns the three-octet big-endian representation of n.
func Uint32To24(n uint32) ([]byte, error) {
	b := make([]byte, 3)
	if err := PutUint24(b, n); err != nil {
		return nil, err
	}
	return b, nil
}

// Uint40To64 reads exactly five big-endian octets.
func Uint40To64(b []byte) (uint64, error) {
	if len(b) != 5 {
		return 0, errors.New("wire: expected five octets")
	}
	return uint64(b[0])<<32 | uint64(binary.BigEndian.Uint32(b[1:])), nil
}

// PutUint40 writes a checked 40-bit integer to the first five octets.
func PutUint40(b []byte, n uint64) error {
	if n > MaxUint40 {
		return errOverflow
	}
	if len(b) < 5 {
		return io.ErrShortBuffer
	}
	b[0] = byte(n >> 32)
	binary.BigEndian.PutUint32(b[1:], uint32(n))
	return nil
}

// Uint64To40 returns the five-octet big-endian representation of n.
func Uint64To40(n uint64) ([]byte, error) {
	b := make([]byte, 5)
	if err := PutUint40(b, n); err != nil {
		return nil, err
	}
	return b, nil
}
