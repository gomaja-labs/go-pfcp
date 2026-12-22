package message

import (
	"bytes"
	"net/netip"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// These synthetic frames isolate the relevant rows, without requiring session state.
func roundTripSessionVector(t *testing.T, m Message, typ, seid byte, body []byte) Message {
	t.Helper()
	wire := append([]byte{0x21, typ, 0, byte(12 + len(body)), 0, 0, 0, 0, 0, 0, 0, seid, 0, 0, 2, 0}, body...)
	if got := encodeTestMessage(t, m); !bytes.Equal(got, wire) {
		t.Fatalf("encoded %x, want %x", got, wire)
	}
	got, err := Parse(wire)
	if err != nil {
		t.Fatal(err)
	}
	if b := encodeTestMessage(t, got); !bytes.Equal(b, wire) {
		t.Fatalf("re-encoded %x, want %x", b, wire)
	}
	return got
}

// TS 29.244 V20.2.0 clauses 5.2.10 and 6.3.5.3, Tables 7.5.9.1-1 and 7.5.9.3-1.
func TestSessionReportPartialAcceptance(t *testing.T) {
	failure := ie.AdditionalFailureInformationFields{
		FailedRuleID:           ie.NewFailedRuleID(ie.RuleIDTypeURR, 42),
		FailureCause:           ie.NewCause(ie.CauseUnknownRule),
		OffendingIEInformation: []*ie.IE{ie.NewOffendingIEInformation(ie.OffendingIEInformationFields{Type: ie.URRID, Value: []byte{0, 0, 0, 42}})},
	}
	m := NewSessionReportResponse(1, 2, ie.NewCause(ie.CauseRequestPartiallyAccepted), failure.IE())
	got := roundTripSessionVector(t, m, 57, 1, []byte{
		0, 19, 0, 1, 3,
		1, 0x99, 0, 24,
		0, 114, 0, 5, 3, 0, 0, 0, 42,
		0, 19, 0, 1, 93,
		1, 0x12, 0, 6, 0, 81, 0, 0, 0, 42,
	}).(*SessionReportResponse)
	if cause, err := got.Cause.Cause(); err != nil || cause != 3 || len(got.AdditionalFailureInformation) != 1 {
		t.Fatal(cause, err, got)
	}
	f, err := got.AdditionalFailureInformation[0].AdditionalFailureInformation()
	if err != nil || len(f.OffendingIEInformation) != 1 {
		t.Fatal(f, err)
	}
	if code, err := f.FailureCause.Cause(); err != nil || code != 93 {
		t.Fatal(code, err)
	}
	if id, err := f.FailedRuleID.FailedRuleID(); err != nil || id != 42 {
		t.Fatal(id, err)
	}
	offending, err := f.OffendingIEInformation[0].OffendingIEInformation()
	if err != nil || offending.Type != ie.URRID || !bytes.Equal(offending.Value, []byte{0, 0, 0, 42}) {
		t.Fatal(offending, err)
	}
}

// TS 29.244 V20.2.0 Tables 7.5.2.1-1, 7.5.3.1-1, 7.5.3.1-7, 7.5.4.1-1 and 7.5.5.1-1.
func TestMediaDistributionSessionMessages(t *testing.T) {
	control := ie.NewMediaDistributionControlInformation(ie.MediaDistributionControlMDFEI | ie.MediaDistributionControlMDFAI)
	request := []byte{1, 0x9b, 0, 1, 3}
	est := roundTripSessionVector(t, NewSessionEstablishmentRequest(0, 2, control), 50, 0, request).(*SessionEstablishmentRequest)
	mod := roundTripSessionVector(t, NewSessionModificationRequest(1, 2, control), 52, 1, request).(*SessionModificationRequest)
	for _, i := range []*ie.IE{est.MediaDistributionControlInformation, mod.MediaDistributionControlInformation} {
		if !i.HasMDFEI() || !i.HasMDFAI() {
			t.Fatal(i)
		}
	}
	addr := ie.MediaDistributionFunctionalityIPAddressFields{Flags: ie.MediaDistributionFunctionalityIPAddressV4, IPv4Address: netip.MustParseAddr("192.0.2.1")}
	info := ie.NewMediaDistributionInformation(ie.NewMediaDistributionFunctionalityIPAddress(addr))
	accepted := ie.NewCause(ie.CauseRequestAccepted)
	response := []byte{0, 19, 0, 1, 1, 1, 0x9a, 0, 9, 1, 0x9c, 0, 5, 2, 192, 0, 2, 1}
	estRsp := roundTripSessionVector(t, NewSessionEstablishmentResponse(1, 2, accepted, info), 51, 1, response).(*SessionEstablishmentResponse)
	modRsp := roundTripSessionVector(t, NewSessionModificationResponse(1, 2, accepted, info), 53, 1, response).(*SessionModificationResponse)
	for _, i := range []*ie.IE{estRsp.MediaDistributionInformation, modRsp.MediaDistributionInformation} {
		fields, err := i.MediaDistributionInformation()
		if err != nil {
			t.Fatal(err)
		}
		got, err := fields.MediaDistributionFunctionalityIPAddress.MediaDistributionFunctionalityIPAddress()
		if err != nil || *got != addr {
			t.Fatal(got, err)
		}
	}
}

// TS 29.244 V20.2.0 Tables 7.5.8.1-1 and 7.5.8.3-1, clause 8.2.289.
func TestMediaDistributionUsageReport(t *testing.T) {
	usage := ie.NewUsageReportWithinSessionReportRequest(ie.NewURRID(42), ie.NewURSEQN(1), ie.NewUsageReportTrigger(1, 0), ie.NewUserPlaneMediaDistributionIndicator(true))
	m := NewSessionReportRequest(1, 2, ie.NewReportType(ie.ReportTypeUSAR), usage)
	got := roundTripSessionVector(t, m, 56, 1, []byte{
		0, 39, 0, 1, 2,
		0, 80, 0, 27,
		0, 81, 0, 4, 0, 0, 0, 42,
		0, 104, 0, 4, 0, 0, 0, 1,
		0, 63, 0, 2, 1, 0,
		1, 0x9d, 0, 1, 1,
	}).(*SessionReportRequest)
	if len(got.UsageReport) != 1 {
		t.Fatal(got)
	}
	f, err := got.UsageReport[0].UsageReportWithinSessionReportRequest()
	if err != nil || !f.UserPlaneMediaDistributionIndicator.HasUPMDI() {
		t.Fatal(f, err)
	}
}
