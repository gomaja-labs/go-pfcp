package wire

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestIntegerWidths(t *testing.T) {
	for n := range 7 {
		b := make([]byte, n)
		if _, err := Uint24To32(b); (err == nil) != (n == 3) {
			t.Fatal(n, err)
		}
		if _, err := Uint40To64(b); (err == nil) != (n == 5) {
			t.Fatal(n, err)
		}
		if err := PutUint24(b, 1); errors.Is(err, io.ErrShortBuffer) != (n < 3) {
			t.Fatal(n, err)
		}
		if err := PutUint40(b, 1); errors.Is(err, io.ErrShortBuffer) != (n < 5) {
			t.Fatal(n, err)
		}
	}
	if b, err := Uint32To24(MaxUint24 + 1); err == nil || b != nil {
		t.Fatal(b, err)
	}
	if b, err := Uint64To40(MaxUint40 + 1); err == nil || b != nil {
		t.Fatal(b, err)
	}
}

func FuzzIntegerWidths(f *testing.F) {
	for _, n := range []uint64{0, 1, 0x123456, MaxUint24, 1 << 24, 0x123456789a, MaxUint40, 1 << 40, ^uint64(0)} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n uint64) {
		var want [8]byte
		binary.BigEndian.PutUint64(want[:], n)
		b, err := Uint64To40(n)
		if (err == nil) != (n <= MaxUint40) {
			t.Fatal(n, err)
		}
		if err == nil {
			if v, e := Uint40To64(b); e != nil || v != n || !bytes.Equal(b, want[3:]) {
				t.Fatal(n, b, v, e)
			}
		}
		x := uint32(n)
		b, err = Uint32To24(x)
		if (err == nil) != (x <= MaxUint24) {
			t.Fatal(x, err)
		}
		if err == nil {
			if v, e := Uint24To32(b); e != nil || v != x || !bytes.Equal(b, want[5:]) {
				t.Fatal(x, b, v, e)
			}
		}
	})
}
