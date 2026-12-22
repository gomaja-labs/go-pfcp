package wire

import "strings"

// TS 23.003 V20.2.0 §§9.1, 9.1.1. Both limits include label length octets.
const (
	maxAPN = 100
	maxNI  = 63
)

// EncodeAPNDNN encodes a full PFCP APN/DNN without a terminating root label.
func EncodeAPNDNN(name string) []byte {
	if !validAPNDNN(name) {
		return nil
	}
	return EncodeStrictFQDN(name)
}

// DecodeAPNDNN returns the full name, or "" for a malformed APN/DNN.
func DecodeAPNDNN(b []byte) string {
	if len(b) > maxAPN {
		return ""
	}
	name := DecodeStrictFQDN(b)
	if !validAPNDNN(name) {
		return ""
	}
	return name
}

// TS 29.244 V20.2.0 §8.2.117 requires the NI and OI together. TS 23.003
// V20.2.0 §§9A, 9.1–9.1.2 use .gprs for both EPS and 5GS. The derived
// .3gppnetwork.org DNS name in §19.4.2.2 is a different representation.
func validAPNDNN(name string) bool {
	// Each dot replaces a length octet except for the first label's length.
	if len(name) >= maxAPN {
		return false
	}
	labels := strings.Split(name, ".")
	for k, label := range labels {
		if !validAPNLabel(label) {
			return false
		}
		labels[k] = strings.ToLower(label)
	}

	n := len(labels) - 3
	if n < 1 || labels[n+2] != "gprs" {
		return false
	}
	// TS 23.003 §9.1.2 permits human-readable aliases such as mccoy.mobile.
	// Treat either numeric marker as an attempted default OI so a malformed
	// pair such as mnc12.mcc345 cannot pass as an alias.
	first, second := labels[n], labels[n+1]
	if numericPLMNLabel(first) || numericPLMNLabel(second) {
		if !validPLMNLabel(first, "mnc") || !validPLMNLabel(second, "mcc") {
			return false
		}
		// TS 23.003 §§9A, 12.7.1: only nid + 11 hex digits identifies an
		// SNPN here. Other labels count toward the NI limit (§9.1.1).
		if nid, ok := strings.CutPrefix(labels[n-1], "nid"); ok && len(nid) == 11 && apnDigits(nid, true) {
			if n == 1 || nid[0] > '2' {
				return false
			}
			n--
		}
	}

	for _, prefix := range []string{"rac", "lac", "sgsn", "rnc"} {
		if strings.HasPrefix(labels[0], prefix) {
			return false
		}
	}
	size := 0
	for _, label := range labels[:n] {
		size += 1 + len(label)
	}
	return size <= maxNI && labels[n-1] != "gprs"
}

// TS 23.003 V20.2.0 §9.1 restricts the label alphabet and both ends.
func validAPNLabel(s string) bool {
	if len(s) == 0 || len(s) > 63 || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if c == '-' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			continue
		}
		return false
	}
	return true
}

func numericPLMNLabel(s string) bool {
	return len(s) > 3 && (s[:3] == "mnc" || s[:3] == "mcc") && apnDigits(s[3:], false)
}

func validPLMNLabel(s, prefix string) bool {
	return len(s) == 6 && strings.HasPrefix(s, prefix) && apnDigits(s[3:], false)
}

func apnDigits(s string, hex bool) bool {
	for i := range len(s) {
		c := s[i]
		if c >= '0' && c <= '9' || hex && c >= 'a' && c <= 'f' {
			continue
		}
		return false
	}
	return true
}
