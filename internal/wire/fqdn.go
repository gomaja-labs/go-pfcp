package wire

import (
	"bytes"
	"strings"
)

// EncodeStrictFQDN encodes a nonempty name without an explicit root.
// TS 29.244 V20.2.0 clauses 8.2.38 and 8.2.131.
func EncodeStrictFQDN(name string) []byte {
	if name == "" || strings.HasSuffix(name, ".") {
		return nil
	}
	return EncodeFQDN(name)
}

// EncodeFQDN encodes a PFCP length-delimited name without a root terminator.
// A trailing dot is accepted as an explicit root. Invalid names return nil:
// labels must contain 1..63 octets and the DNS name, including the implicit
// root octet, must fit in 255 octets (RFC 1035 section 3.1; RFC 2181 section 11).
func EncodeFQDN(fqdn string) []byte {
	if fqdn == "" || fqdn == "." {
		return []byte{0}
	}
	fqdn = strings.TrimSuffix(fqdn, ".")
	if len(fqdn) > 253 {
		return nil
	}
	b := make([]byte, 0, len(fqdn)+1)
	for label := range strings.SplitSeq(fqdn, ".") {
		if len(label) == 0 || len(label) > 63 {
			return nil
		}
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	return b
}

// DecodeFQDN decodes an uncompressed PFCP name. A malformed name returns the
// empty string, never a partial prefix. Compression pointers are not accepted.
// RFC 1035 section 3.1; RFC 2181 section 11.
func DecodeFQDN(b []byte) string { return decodeFQDN(b, true) }

// DecodeStrictFQDN rejects empty names and terminal root labels.
// TS 29.244 V20.2.0 clauses 8.2.38 and 8.2.131.
func DecodeStrictFQDN(b []byte) string { return decodeFQDN(b, false) }

func decodeFQDN(b []byte, allowRoot bool) string {
	if len(b) == 0 || len(b) > 255 {
		return ""
	}
	var name strings.Builder
	name.Grow(len(b) - 1)
	for offset := 0; offset < len(b); {
		length := int(b[offset])
		offset++
		if length == 0 {
			if !allowRoot || offset != len(b) {
				return ""
			}
			return name.String()
		}
		if length > 63 || length > len(b)-offset {
			return ""
		}
		label := b[offset : offset+length]
		// A literal dot cannot round-trip through the dotted string representation.
		if bytes.IndexByte(label, '.') >= 0 {
			return ""
		}
		if name.Len() != 0 {
			name.WriteByte('.')
		}
		name.Write(label)
		offset += length
	}
	if len(b) > 254 {
		return ""
	}
	return name.String()
}
