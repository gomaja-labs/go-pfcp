// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import "github.com/gomaja-labs/go-pfcp/internal/wire"

// NewNetworkInstance creates a new NetworkInstance IE.
// The value is an octet string carried unchanged; no character set is imposed or checked.
// TS 29.244 V20.2.0 clause 8.2.4: no text repertoire is specified for this identifier.
func NewNetworkInstance(instance string) *IE {
	return newStringIE(NetworkInstance, instance)
}

// NewNetworkInstanceFQDN creates a new NetworkInstance IE from the given
// FQDN string.
func NewNetworkInstanceFQDN(fqdn string) *IE {
	return newFQDNIE(NetworkInstance, fqdn)
}

// NetworkInstance returns the unchanged octet string.
func (i *IE) NetworkInstance() (string, error) {
	b, err := i.networkInstancePayload()
	return string(b), err
}

func (i *IE) networkInstancePayload() ([]byte, error) {
	if i == nil {
		return nil, ErrIENotFound
	}
	if i.Type != NetworkInstance {
		return nil, &InvalidTypeError{Type: i.Type}
	}
	return i.payloadAtLeast(1)
}

// NetworkInstanceFQDN decodes a Network Instance encoded as a domain name.
func (i *IE) NetworkInstanceFQDN() (string, error) {
	b, err := i.networkInstancePayload()
	if err != nil {
		return "", err
	}
	return decodeFQDNValue(b)
}

// NetworkInstanceHeuristic decodes a domain name when possible and otherwise
// returns the original octet string (TS 29.244 §8.2.4).
func (i *IE) NetworkInstanceHeuristic() (string, error) {
	b, err := i.networkInstancePayload()
	if err != nil {
		return "", err
	}
	if name := wire.DecodeFQDN(b); name != "" {
		return name, nil
	}
	return string(b), nil
}
