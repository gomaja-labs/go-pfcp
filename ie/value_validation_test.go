package ie_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func requireInvalidDecode(t *testing.T, typ ie.IEType, err error) {
	t.Helper()
	var de *ie.DecodeError
	if !errors.As(err, &de) || de.Type != typ || !errors.Is(err, ie.ErrInvalidValue) {
		t.Fatalf("%v: %v", typ, err)
	}
}

func TestNumericWireBoundaries(t *testing.T) {
	for _, tc := range []struct {
		typ   ie.IEType
		newIE func(uint8) *ie.IE
		get   func(*ie.IE) (uint8, error)
	}{{ie.Metric, ie.NewMetric, (*ie.IE).Metric}, {ie.Weight, ie.NewWeight, (*ie.IE).Weight}} {
		for n := range 256 {
			v := byte(n)
			_, err := tc.newIE(v).Marshal()
			if (n > 100) != errors.Is(err, ie.ErrInvalidValue) {
				t.Fatalf("%v(%d): %v", tc.typ, n, err)
			}
			item := ie.New(tc.typ, []byte{v})
			got, err := tc.get(item)
			want := v
			if n > 100 {
				want = 0
			}
			if err != nil || got != want || item.Payload[0] != v {
				t.Fatalf("%v %d => %d (%v)", tc.typ, n, got, err)
			}
		}
	}
	m := ie.NewMultiplier(-2, -3)
	if !bytes.Equal(m.Payload, []byte{255, 255, 255, 255, 255, 255, 255, 254, 255, 255, 255, 253}) {
		t.Fatal(m.Payload)
	}
	if v, e := m.ValueDigits(); v != -2 || e != nil {
		t.Fatal(v, e)
	}
	if v, e := m.Exponent(); v != -3 || e != nil {
		t.Fatal(v, e)
	}
	if v, e := ie.New(ie.CumulativeRateRatioThreshold, []byte{128, 0, 0, 0}).CumulativeRateRatioThreshold(); e != nil || v != -1<<31 {
		t.Fatal(v, e)
	}
	assertInvalidConstructor(t, ie.NewNumberOfReports(0))
	_, err := ie.New(ie.NumberOfReports, []byte{0, 0}).NumberOfReports()
	requireInvalidDecode(t, ie.NumberOfReports, err)
	_, err = ie.New(ie.RATType, []byte{0}).RATType()
	requireInvalidDecode(t, ie.RATType, err)
	assertInvalidConstructor(t, ie.NewFlowInformation(4, ""))
	assertInvalidConstructor(t, ie.NewFlowInformation(1, strings.Repeat("x", 65533)))
	desc := strings.Repeat("x", 65532)
	flow := ie.NewFlowInformation(3, desc)
	if b, err := flow.Marshal(); err != nil || len(b) != 65539 || !bytes.Equal(b[4:7], []byte{3, 255, 252}) {
		t.Fatal(len(b), err)
	}
}

func TestFQCSIDRemovalAndTypeChecks(t *testing.T) {
	assertInvalidConstructor(t, ie.NewFQCSID("::", 1))
	removal := ie.NewFQCSID("0.0.0.0", 1)
	if b, err := removal.FQCSID(); err != nil || !bytes.Equal(b, []byte{0, 0, 0, 0, 0, 1}) {
		t.Fatal(b, err)
	}
	for _, wire := range [][]byte{{0, 0, 0, 0, 1, 1}, {0x20, 0, 0, 0, 0, 1}, append([]byte{0x10}, make([]byte, 17)...)} {
		item := ie.New(ie.FQCSID, wire)
		_, err := item.FQCSID()
		requireInvalidDecode(t, ie.FQCSID, err)
	}
	wrong := ie.New(ie.Cause, nil)
	_, a := wrong.NodeIDType()
	_, b := wrong.NodeAddress()
	_, c := wrong.CSIDs()
	_, d := wrong.TimeOffsetMeasurement()
	for _, err := range []error{a, b, c, d} {
		var e *ie.InvalidTypeError
		if !errors.As(err, &e) {
			t.Fatal(err)
		}
	}
}

func TestBooleanFlagPositions(t *testing.T) {
	for _, tc := range []struct {
		item *ie.IE
		want byte
	}{
		{ie.NewMeasurementMethod(true, false, false), 4}, {ie.NewMeasurementMethod(false, true, false), 2}, {ie.NewMeasurementMethod(false, false, true), 1},
		{ie.NewGTPUPathInterfaceType(true, false), 2}, {ie.NewGTPUPathInterfaceType(false, true), 1},
		{ie.NewPFCPAssociationReleaseRequest(true, false), 1}, {ie.NewPFCPAssociationReleaseRequest(false, true), 2},
		{ie.NewProxying(true, false), 1}, {ie.NewProxying(false, true), 2},
		{ie.NewQoSReportTrigger(true, false, false), 1}, {ie.NewQoSReportTrigger(false, true, false), 2}, {ie.NewQoSReportTrigger(false, false, true), 4},
		{ie.NewRequestedClockDriftInformation(true, false), 1}, {ie.NewRequestedClockDriftInformation(false, true), 2},
		{ie.NewUsageInformation(true, false, false, false), 8}, {ie.NewUsageInformation(false, true, false, false), 4},
		{ie.NewUsageInformation(false, false, true, false), 2}, {ie.NewUsageInformation(false, false, false, true), 1},
		{ie.NewATSSSLLControlInformation(false), 0}, {ie.NewATSSSLLInformation(false), 0}, {ie.NewMPTCPControlInformation(false), 0},
		{ie.NewMTEDTControlInformation(false), 0}, {ie.NewRDSConfigurationInformation(false), 0}, {ie.NewRequestedAccessAvailabilityInformation(true), 1},
	} {
		if !bytes.Equal(tc.item.Payload, []byte{tc.want}) {
			t.Errorf("%v: %x want %x", tc.item.Type, tc.item.Payload, tc.want)
		}
	}
	for bit, v := range []uint8{ie.ReportTypeDLDR, ie.ReportTypeUSAR, ie.ReportTypeERIR, ie.ReportTypeUPIR, ie.ReportTypeTMIR, ie.ReportTypeSESR, ie.ReportTypeUISR} {
		if v != 1<<bit || !bytes.Equal(ie.NewReportType(v).Payload, []byte{v}) {
			t.Error(bit, v)
		}
	}
	if !ie.NewPacketReplicationAndDetectionCarryOnInformation(2).HasPRIN19I() {
		t.Fatal("PRIN19I missing")
	}
}

func TestTypedOctetMasks(t *testing.T) {
	for _, tc := range []struct {
		typ  ie.IEType
		mask byte
		get  func(*ie.IE) (uint8, error)
	}{
		{ie.AccessAvailabilityInformation, 0x0f, (*ie.IE).AccessAvailabilityInformation},
		{ie.ATSSSLLControlInformation, 0x01, (*ie.IE).ATSSSLLControlInformation},
		{ie.ATSSSLLInformation, 0x01, (*ie.IE).ATSSSLLInformation},
		{ie.CreateBridgeRouterInfo, 0x03, (*ie.IE).CreateBridgeRouterInfo},
		{ie.DataStatus, 0x03, (*ie.IE).DataStatus},
		{ie.DestinationInterface, 0x0f, (*ie.IE).DestinationInterface},
		{ie.EthernetFilterProperties, 0x01, (*ie.IE).EthernetFilterProperties},
		{ie.EthernetPDUSessionInformation, 0x01, (*ie.IE).EthernetPDUSessionInformation},
		{ie.GTPUPathInterfaceType, 0x03, (*ie.IE).GTPUPathInterfaceType},
		{ie.IPVersion, 0x03, (*ie.IE).IPVersion},
		{ie.MeasurementInformation, 0xff, (*ie.IE).MeasurementInformation},
		{ie.MeasurementMethod, 0x07, (*ie.IE).MeasurementMethod},
		{ie.MPTCPControlInformation, 0x01, (*ie.IE).MPTCPControlInformation},
		{ie.MTEDTControlInformation, 0x01, (*ie.IE).MTEDTControlInformation},
		{ie.MultipathApplicableIndication, 0x03, (*ie.IE).MultipathApplicableIndication},
		{ie.NodeReportType, 0x7f, (*ie.IE).NodeReportType},
		{ie.OCIFlags, 0x01, (*ie.IE).OCIFlags},
		{ie.PacketReplicationAndDetectionCarryOnInformation, 0x0f, (*ie.IE).PacketReplicationAndDetectionCarryOnInformation},
		{ie.PagingPolicyIndicator, 7, (*ie.IE).PagingPolicyIndicator},
		{ie.PDNType, 0x07, (*ie.IE).PDNType},
		{ie.PFCPAssociationReleaseRequest, 0x03, (*ie.IE).PFCPAssociationReleaseRequest},
		{ie.PFCPASReqFlags, 0x01, (*ie.IE).PFCPASReqFlags},
		{ie.PFCPASRspFlags, 0x03, (*ie.IE).PFCPASRspFlags},
		{ie.PFCPAUReqFlags, 0x01, (*ie.IE).PFCPAUReqFlags},
		{ie.PFCPSEReqFlags, 0x0f, (*ie.IE).PFCPSEReqFlags},
		{ie.PFCPSMReqFlags, 0x7f, (*ie.IE).PFCPSMReqFlags},
		{ie.PFCPSRReqFlags, 0x03, (*ie.IE).PFCPSRReqFlags},
		{ie.PFCPSRRspFlags, 0x01, (*ie.IE).PFCPSRRspFlags},
		{ie.Priority, 0x0f, (*ie.IE).Priority},
		{ie.Proxying, 0x03, (*ie.IE).Proxying},
		{ie.QFI, 0x3f, (*ie.IE).QFI},
		{ie.QoSReportTrigger, 0x07, (*ie.IE).QoSReportTrigger},
		{ie.RDSConfigurationInformation, 0x01, (*ie.IE).RDSConfigurationInformation},
		{ie.ReportType, 0x7f, (*ie.IE).ReportType},
		{ie.ReportingFrequency, 3, (*ie.IE).ReportingFrequency},
		{ie.RequestedAccessAvailabilityInformation, 0x01, (*ie.IE).RequestedAccessAvailabilityInformation},
		{ie.RequestedClockDriftInformation, 0x03, (*ie.IE).RequestedClockDriftInformation},
		{ie.RQI, 0x01, (*ie.IE).RQI},
		{ie.SourceInterface, 0x0f, (*ie.IE).SourceInterface},
		{ie.SteeringFunctionality, 0x0f, (*ie.IE).SteeringFunctionality},
		{ie.SteeringMode, 0x0f, (*ie.IE).SteeringMode},
		{ie.TGPPInterfaceType, 0x3f, (*ie.IE).TGPPInterfaceType},
		{ie.UsageInformation, 0x0f, (*ie.IE).UsageInformation},
	} {
		i := ie.New(tc.typ, []byte{255})
		got, err := tc.get(i)
		if err != nil || got != tc.mask || i.Payload[0] != 255 {
			t.Errorf("%v: %02x, want %02x, error %v", tc.typ, got, tc.mask, err)
		}
	}
}

// TS 29.244 V20.2.0 Table 8.2.124-1 and §7.6.8 distinguish spare values
// from invalid ones. TestSenderOctetRanges covers the sender's 0..4 limit.
func TestSteeringFunctionalityReceiveSpareValues(t *testing.T) {
	for value := byte(5); value <= 15; value++ {
		for _, raw := range []byte{value, 0xf0 | value} {
			i := ie.New(ie.SteeringFunctionality, []byte{raw})
			got, err := i.SteeringFunctionality()
			if err != nil || got != value || i.Payload[0] != raw {
				t.Errorf("wire %#02x: got %d, %v, payload %x, want %d with unchanged payload", raw, got, err, i.Payload, value)
			}
		}
	}
}

func TestSenderOctetRanges(t *testing.T) {
	for _, tc := range []struct {
		newIE    func(uint8) *ie.IE
		min, max byte
	}{
		{ie.NewCreateBridgeRouterInfo, 0, 3}, {ie.NewSteeringFunctionality, 0, 4}, {ie.NewSteeringMode, 0, 4}, {ie.NewPriority, 0, 6},
		{ie.NewQFI, 0, 63}, {ie.NewPagingPolicyIndicator, 0, 7}, {ie.NewSourceInterface, 0, 4}, {ie.NewDestinationInterface, 0, 5},
		{ie.NewTGPPInterfaceType, 0, 31}, {ie.NewPDNType, 1, 5}, {ie.NewRQI, 0, 1}, {ie.NewReportType, 1, 127}, {ie.NewNodeReportType, 1, 127},
		{ie.NewMeasurementInformation, 1, 255}, {ie.NewOuterHeaderRemoval, 0, 8},
	} {
		for n := range 256 {
			v := byte(n)
			item := tc.newIE(v)
			b, e := item.Marshal()
			if v < tc.min || v > tc.max {
				if !errors.Is(e, ie.ErrInvalidValue) {
					t.Fatalf("%v accepted %d", item.Type, n)
				}
			} else if e != nil || len(b) != 5 || b[4] != v {
				t.Fatalf("%v rejected %d: %v", item.Type, n, e)
			}
		}
	}
	for _, item := range []*ie.IE{
		ie.NewAccessAvailabilityInformation(2, 0), ie.NewAccessAvailabilityInformation(0, 2), ie.NewAccessAvailabilityInformation(255, 255),
		ie.NewMeasurementMethod(false, false, false), ie.NewRequestedClockDriftInformation(false, false), ie.NewRequestedAccessAvailabilityInformation(false),
		ie.NewPFCPSMReqFlags(0x18), ie.NewPFCPSMReqFlags(0x80), ie.NewIPVersion(false, false),
		ie.NewReportingTriggers(), ie.NewReportingTriggers(0, 0, 0), ie.NewReportingTriggers(1, 2, 4),
		ie.NewUsageReportTrigger(), ie.NewUsageReportTrigger(0), ie.NewUsageReportTrigger(1, 2, 64),
	} {
		assertInvalidConstructor(t, item)
	}
}

func TestTriggerSelections(t *testing.T) {
	for _, item := range []*ie.IE{ie.NewReportingTriggers(1), ie.NewUsageReportTrigger(1)} {
		if !bytes.Equal(item.Payload, []byte{1, 0}) {
			t.Fatal(item.Type, item.Payload)
		}
	}
	raw := []byte{0, 0, 0x80, 0x01}
	if b, e := ie.New(ie.ReportingTriggers, raw).ReportingTriggers(); e != nil || !bytes.Equal(b, raw) {
		t.Fatal(b, e)
	}
	if b, e := ie.New(ie.UsageReportTrigger, raw).UsageReportTrigger(); e != nil || !bytes.Equal(b, raw) {
		t.Fatal(b, e)
	}
	for _, v := range []byte{0, 128} {
		if x, e := ie.New(ie.ReportType, []byte{v}).ReportType(); x != 0 || e != nil {
			t.Fatal(x, e)
		}
		_, err := ie.New(ie.ReportingFrequency, []byte{v}).ReportingFrequency()
		requireInvalidDecode(t, ie.ReportingFrequency, err)
		_, err = ie.New(ie.RequestedQoSMonitoring, []byte{0, v}).RequestedQoSMonitoring()
		requireInvalidDecode(t, ie.RequestedQoSMonitoring, err)
		if _, err := ie.ParsePacketRateFields([]byte{v}); !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(err)
		}
	}
}

func TestOuterHeaderRemovalForms(t *testing.T) {
	one := ie.NewOuterHeaderRemoval(8)
	if v, err := one.GTPExtensionHeaderDeletion(); v != 0 || !errors.Is(err, ie.ErrIENotFound) {
		t.Fatal(v, err)
	}
	item := ie.NewOuterHeaderRemovalWithExtHeaderDeletion(8, 1)
	if !bytes.Equal(item.Payload, []byte{8, 1}) {
		t.Fatal(item.Payload)
	}
	for _, ext := range []byte{0, 1} {
		item.Payload[1] = ext | 0xfe
		if v, err := item.GTPExtensionHeaderDeletion(); err != nil || v != ext {
			t.Fatal(v, err)
		}
	}
	assertInvalidConstructor(t, ie.NewOuterHeaderRemovalWithExtHeaderDeletion(0, 0))
	assertInvalidConstructor(t, ie.NewOuterHeaderRemovalWithExtHeaderDeletion(9, 1))
	assertInvalidConstructor(t, ie.NewOuterHeaderRemovalWithExtHeaderDeletion(0, 2))
	_, err := ie.New(ie.OuterHeaderRemoval, []byte{9}).OuterHeaderRemovalDescription()
	requireInvalidDecode(t, ie.OuterHeaderRemoval, err)
}

func TestRetainedFieldErrorsAndNilReceivers(t *testing.T) {
	long := strings.Repeat("a", 65536)
	for _, item := range []*ie.IE{
		ie.NewRedirectInformation(ie.RedirectAddrURL, long), ie.NewRemoteGTPUPeer(10, "192.0.2.1", "", 0, long, time.Time{}),
		ie.NewSDFFilter(long, nil, nil, nil, 0), ie.NewPMFControlInformation(4, make([]byte, 256)...),
		ie.NewRedirectInformationFromFields(&ie.RedirectInformationFields{ServerAddrLength: 1}),
		ie.NewRemoteGTPUPeerFromFields(&ie.RemoteGTPUPeerFields{Flags: 6, IPv4Address: []byte{1, 2, 3, 4}}),
		ie.NewSDFFilterFromFields(&ie.SDFFilterFields{Flags: 1, FDLength: 1}),
	} {
		if _, e := item.Marshal(); !errors.Is(e, ie.ErrInvalidValue) || !errors.Is(e, ie.ErrInvalidLength) {
			t.Error(item.Type, e)
		}
	}
	var dec *ie.DecodeError
	var enc *ie.EncodeError
	for _, err := range []error{dec, enc, (*ie.InvalidTypeError)(nil), (*ie.InvalidNodeIDError)(nil)} {
		if err.Error() == "" || errors.Unwrap(err) != nil {
			t.Errorf("%T: unsafe nil result", err)
		}
	}
	if dec.IEType() != 0 || enc.IEType() != 0 {
		t.Fatal("nonzero nil IE type")
	}
}

// TestPFDAdditionalLengths covers the IE boundary and a 2^32-octet aggregate.
func TestPFDAdditionalLengths(t *testing.T) {
	large := make([]string, 1<<16)
	entry := strings.Repeat("x", 65534)
	for i := range large {
		large[i] = entry
	}
	for _, url := range []bool{false, true} {
		newFields := func(values []string) *ie.PFDContentsFields {
			if url {
				return ie.NewPFDContentsFields("", "", "", nil, "", nil, values, nil)
			}
			return ie.NewPFDContentsFields("", "", "", nil, "", values, nil, nil)
		}
		good := newFields([]string{entry[:65529]})
		if b, err := good.Marshal(); err != nil || len(b) != 65535 || good.MarshalLen() != len(b) {
			t.Fatal(url, len(b), err)
		}
		for _, tc := range []struct {
			values []string
			length uint16
		}{
			{[]string{entry[:65530]}, 65532}, // list fits, complete IE does not
			{[]string{entry[:65533]}, 65535},
			{[]string{entry[:65532], ""}, 0},
			{[]string{entry, "x"}, 0},
			{make([]string, 32768), 0}, // prefixes alone exhaust the budget
			{large, 0},
		} {
			f := newFields(tc.values)
			afd, aurl := tc.length, uint16(0)
			if url {
				afd, aurl = aurl, afd
			}
			if f.MarshalLen() != 0 || f.AFDLength != afd || f.AURLLength != aurl {
				t.Fatalf("url=%t: lengths %d, %d, %d", url, f.AFDLength, f.AURLLength, f.MarshalLen())
			}
			if _, err := f.Marshal(); !errors.Is(err, ie.ErrInvalidLength) {
				t.Fatal(url, err)
			}
			if err := f.MarshalTo(nil); !errors.Is(err, ie.ErrInvalidLength) {
				t.Fatal(url, err)
			}
		}
	}
}

// TestHeaderEnrichmentFieldValue checks RFC 9110 §5.5 in both directions.
func TestHeaderEnrichmentFieldValue(t *testing.T) {
	check := func(value string, valid bool) {
		t.Helper()
		wire := append([]byte{0, 1, 'X', byte(len(value))}, value...)
		encoded, encErr := ie.NewHeaderEnrichment(0, "X", value).Marshal()
		decoded, decErr := ie.ParseHeaderEnrichmentFields(wire)
		if valid {
			if encErr != nil || decErr != nil || !bytes.Equal(encoded[4:], wire) || decoded.HeaderFieldValue != value {
				t.Errorf("valid %q: encode %v, decode %v", value, encErr, decErr)
			}
		} else if !errors.Is(encErr, ie.ErrInvalidValue) || !errors.Is(decErr, ie.ErrInvalidValue) {
			t.Errorf("invalid %q: encode %v, decode %v", value, encErr, decErr)
		}
	}
	for _, value := range []string{" value", "value ", "\tvalue", "value\t", " ", "\t"} {
		check(value, false)
	}
	for _, value := range []string{"", "a\tb", "a b", "\x80 \t\xff", "!~"} {
		check(value, true)
	}
	for c := range 256 {
		check(string([]byte{'a', byte(c), 'b'}), c == '\t' || c >= 0x20 && c != 0x7f)
	}
}

// TestOuterHeaderCreationDescription checks Note 7 after spare-bit masking.
func TestOuterHeaderCreationDescription(t *testing.T) {
	for _, flags := range []byte{4, 0xfc} {
		wire := []byte{1, flags, 0, 0, 0, 1, 192, 0, 2, 1}
		if _, err := ie.ParseOuterHeaderCreationFields(wire); !errors.Is(err, ie.ErrInvalidValue) {
			t.Fatal(flags, err)
		}
		if _, err := ie.ParseOuterHeaderCreationFields([]byte{0, flags}); err != nil {
			t.Fatal(flags, err)
		}
	}
}

// TS 29.244 V20.2.0 Table 8.2.124-1 and Tables 7.5.2.8-1, 7.5.4.16-1.
func TestSteeringFunctionalityWire(t *testing.T) {
	for k, value := range []byte{
		ie.SteeringFunctionalityATSSSLL, ie.SteeringFunctionalityMPTCP,
		ie.SteeringFunctionalityMPQUICUDP, ie.SteeringFunctionalityMPQUICIP, ie.SteeringFunctionalityMPQUICE,
	} {
		child := ie.NewSteeringFunctionality(value)
		for _, tc := range []struct {
			item *ie.IE
			wire []byte
		}{
			{child, []byte{0, 171, 0, 1, byte(k)}},
			{ie.NewCreateMAR(child), []byte{0, 165, 0, 5, 0, 171, 0, 1, byte(k)}},
			{ie.NewUpdateMAR(child), []byte{0, 169, 0, 5, 0, 171, 0, 1, byte(k)}},
		} {
			if b, err := tc.item.Marshal(); err != nil || !bytes.Equal(b, tc.wire) {
				t.Fatalf("%v value %d: %x, %v", tc.item.Type, value, b, err)
			}
			i, err := ie.Parse(tc.wire)
			if err != nil {
				t.Fatal(err)
			}
			if b, err := i.Marshal(); err != nil || !bytes.Equal(b, tc.wire) {
				t.Fatalf("re-encode: %x, %v", b, err)
			}
			switch i.Type {
			case ie.CreateMAR:
				f, err := i.CreateMAR()
				if err != nil {
					t.Fatal(err)
				}
				i = f.SteeringFunctionality
			case ie.UpdateMAR:
				f, err := i.UpdateMAR()
				if err != nil {
					t.Fatal(err)
				}
				i = f.SteeringFunctionality
			}
			if got, err := i.SteeringFunctionality(); err != nil || got != byte(k) {
				t.Fatalf("got %d, %v, want %d", got, err, k)
			}
		}
	}
}
