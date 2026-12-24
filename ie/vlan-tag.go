package ie

import "io"

// TS 29.244 V20.2.0 clauses 8.2.94 and 8.2.95 use the same layout for
// both tags. The high VID nibble shares octet 6 with DEI and PCP.
func decodeVLANTag(b []byte) (CTAGFields, error) {
	var v CTAGFields
	if len(b) < 3 {
		return v, io.ErrUnexpectedEOF
	}
	v.Flags = b[0] & 7
	if v.Flags == 0 {
		return v, ErrInvalidValue
	}
	if v.HasPCP() {
		v.PCP = b[1] & 7
	}
	if v.HasDEI() {
		v.DEIFlag = b[1] >> 3 & 1
	}
	if v.HasVID() {
		v.CVID = uint16(b[1]&0xf0)<<4 | uint16(b[2])
	}
	return v, nil
}

func marshalVLANTag(b []byte, v CTAGFields) error {
	if v.Flags == 0 || v.Flags > 7 || v.PCP > 7 || v.DEIFlag > 1 || v.CVID > 4095 {
		return ErrInvalidValue
	}
	if !v.HasPCP() && v.PCP != 0 || !v.HasDEI() && v.DEIFlag != 0 || !v.HasVID() && v.CVID != 0 {
		return ErrInvalidValue
	}
	if len(b) < 3 {
		return io.ErrShortBuffer
	}
	tag := vlanTagOctets(v)
	copy(b, tag[:])
	return nil
}

// vlanTagOctets packs a validated or decoded tag, including embedded tags.
func vlanTagOctets(v CTAGFields) [3]byte {
	return [3]byte{v.Flags, byte(v.CVID>>8)<<4 | v.DEIFlag<<3 | v.PCP, byte(v.CVID)}
}

// TS 29.244 V20.2.0 clauses 8.2.103 and 8.2.104 embed tag values
// without IE headers. Check the type and retained error before discarding them.
func macTagValues(ctag, stag *IE) ([]byte, []byte, error) {
	var tags [2][]byte
	for k, tag := range [...]*IE{ctag, stag} {
		if tag == nil {
			continue
		}
		if tag.err != nil {
			return nil, nil, tag.err
		}
		if tag.Type != [...]IEType{CTAG, STAG}[k] {
			return nil, nil, &InvalidTypeError{Type: tag.Type}
		}
		if len(tag.Payload) == 0 {
			return nil, nil, ErrInvalidLength
		}
		tags[k] = tag.Payload
	}
	return tags[0], tags[1], nil
}

func validateEmbeddedTags(ctag, stag []byte, send bool) error {
	for k, b := range [...][]byte{ctag, stag} {
		if len(b) == 0 {
			continue
		}
		var v CTAGFields
		if k == 0 {
			c, err := ParseCTAGFields(b)
			if err != nil {
				return err
			}
			v = *c
		} else {
			s, err := ParseSTAGFields(b)
			if err != nil {
				return err
			}
			v = CTAGFields(*s)
		}
		if send {
			var wire [3]byte
			if err := marshalVLANTag(wire[:], v); err != nil {
				return err
			}
			if len(b) != 3 || wire != [3]byte(b) {
				return ErrInvalidValue
			}
		}
	}
	return nil
}
