package ie

import "net"

// Address presence and family follow the selecting flag, never the slice length.
// TS 29.244 V20.2.0 clause 8.1.2 and each caller's address-field clause.
func ipv4FieldValid(ip net.IP, present bool) bool {
	if !present {
		return ip == nil
	}
	return ip.To4() != nil
}
func ipv6FieldValid(ip net.IP, present bool) bool {
	if !present {
		return ip == nil
	}
	return ip.To16() != nil && ip.To4() == nil
}

// Keep a malformed nonempty argument distinguishable from an absent argument,
// so the fields encoder and IE constructor both report ErrInvalidValue.
func parseIPArgument(value string) net.IP {
	if value == "" {
		return nil
	}
	if ip := net.ParseIP(value); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			return v4
		}
		return ip
	}
	return net.IP{}
}

// ownAddresses detaches just the retained address fields in one allocation.
// Keep absent fields nil and limit capacity so appending cannot affect a peer.
// TS 29.244 §§8.2.3, 8.2.37, 8.2.56 and 8.2.62 permit trailing extensions.
func ownAddresses(v4, v6 net.IP) (net.IP, net.IP) {
	if v4 == nil && v6 == nil {
		return nil, nil
	}
	buf := make(net.IP, len(v4)+len(v6))
	if v4 != nil {
		n := copy(buf, v4)
		v4, buf = buf[:n:n], buf[n:]
	}
	if v6 != nil {
		copy(buf, v6)
		v6 = buf
	}
	return v4, v6
}
