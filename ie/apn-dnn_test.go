package ie_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// Encode the test labels independently, including malformed ones.
func apnLabels(s string) []byte {
	var b []byte
	for label := range strings.SplitSeq(s, ".") {
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	return b
}

// TS 29.244 V20.2.0 §8.2.117 and TS 23.003 V20.2.0 §§9A, 9.1–9.1.2, 12.7.1.
func TestFullAPNDNN(t *testing.T) {
	const oi = ".mnc012.mcc345.gprs"
	ni63 := strings.Repeat("x", 62)
	multi63 := "svc." + strings.Repeat("y", 58)
	// A human-readable operator identifier can reach the full 100 octets.
	alias := "." + strings.Repeat("a", 15) + "." + strings.Repeat("b", 15) + ".gprs"
	if len(apnLabels(multi63)) != 63 || len(apnLabels(ni63+alias)) != 100 {
		t.Fatal("incorrect boundary fixture")
	}
	for _, name := range []string{
		"internet" + oi, "ims" + oi, "SvC.5G-a.MnC001.McC001.GpRs",
		"1" + oi, ni63 + oi, multi63 + oi, ni63 + alias,
		"nid.mnc012.mcc345.gprs", "nidservice.mnc012.mcc345.gprs",
		"ims.company.region.gprs", "ims.mccoy.mobile.gprs", "ims.mncgroup.McCoy.gprs",
		// Without a complete 11-hex-digit NID these labels belong to the NI.
		"ims.nid" + oi, "ims.nid000007ed9d" + oi, "ims.nid000007ed9d50" + oi,
		"ims.nid000007ed9dZ" + oi, strings.Repeat("x", 58) + ".nid" + oi,
		"ims.nid000007ed9d5" + oi,
		multi63 + ".NID1aBcDEf0123" + oi, "iot.nid20000000000" + oi,
	} {
		raw := apnLabels(name)
		item := ie.NewAPNDNN(name)
		want := append([]byte{0, 159, 0, byte(len(raw))}, raw...)
		if b, err := item.Marshal(); err != nil || !bytes.Equal(b, want) {
			t.Errorf("%q: %x, %v, want %x", name, b, err, want)
		}
		i, err := ie.Parse(want)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := i.APNDNN(); err != nil || got != name {
			t.Errorf("%q: decoded %q, %v", name, got, err)
		}
	}
	for _, name := range []string{
		"", ".", "internet", "ims", "some.apn.example", "mnc012.mcc345.gprs",
		"ims.mnc012.mcc345.3gppnetwork.org", "ims.apn.epc.mnc012.mcc345.3gppnetwork.org",
		"ims.nid000007ed9d5.mnc012.mcc345.3gppnetwork.org",
		"ims.mnc12.mcc345.gprs", "ims.mnc012.mcc34.gprs", "ims.mnc0123.mcc345.gprs",
		"ims.mnc12.mcc34.gprs",
		"ims.mncABC.mcc345.gprs", "ims.mnc012.mcc34x.gprs", "ims.mcc345.mnc012.gprs",
		"ims.mnc012.gprs", "ims.mnc012.foo.gprs", "ims.foo.mcc345.gprs",
		"ims.nid300007ed9d5" + oi, "nid000007ed9d5" + oi,
		strings.Repeat("x", 59) + ".nid" + oi, "ims.gprs.nid000007ed9d5" + oi,
		ni63 + "x" + oi, multi63 + "x" + oi, ni63 + "x.nid000007ed9d5" + oi,
		ni63 + ".x" + alias[1:], "ims." + strings.Repeat("z", 64) + ".op.gprs",
		".ims" + oi, "ims." + oi, "ims" + oi + ".", "*" + oi,
		"rAc1" + oi, "LAC" + oi, "sgsn.test" + oi, "RnCx" + oi,
		"gprs" + oi, "ims.GpRs" + oi, "-x" + oi, "x-" + oi,
		"f.o_o" + oi, "im s" + oi, "im\x00s" + oi, "é" + oi, "ims.-abc.def.gprs",
	} {
		if _, err := ie.NewAPNDNN(name).Marshal(); !errors.Is(err, ie.ErrInvalidValue) {
			t.Errorf("constructor accepted %q: %v", name, err)
		}
		if _, err := ie.New(ie.APNDNN, apnLabels(name)).APNDNN(); !errors.Is(err, ie.ErrMalformed) {
			t.Errorf("decoder accepted %q: %v", name, err)
		}
	}
	valid := apnLabels("ims" + oi)
	for _, raw := range [][]byte{valid[:len(valid)-1], append(valid, 0), append([]byte{0xc0, 0}, valid...), append([]byte{3, 'a', '.', 'b'}, valid...)} {
		if _, err := ie.New(ie.APNDNN, raw).APNDNN(); !errors.Is(err, ie.ErrMalformed) {
			t.Errorf("accepted malformed labels %x: %v", raw, err)
		}
	}
}
