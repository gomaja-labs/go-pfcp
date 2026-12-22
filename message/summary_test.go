package message

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func TestRedactedMetadata(t *testing.T) {
	const imsi, imei, msisdn = "001010123456789", "123456789012345", "15551234567"
	const fqdn, ip, secret = "private.example", "192.0.2.77", "secret-value"
	const seid = 987654321012345678
	ies := []*ie.IE{
		ie.NewUserID(7, imsi, imei, msisdn, ""),
		ie.NewFTEID(1, 1234567890, net.ParseIP(ip), nil, 0),
		ie.NewNodeIDFQDN(fqdn),
		ie.NewKeyIDAndSharedSecretOWAMPOrTWAMP("key-id", secret),
		ie.NewVendorSpecificIE(0x8001, 77, []byte(imsi+" "+imei+" "+msisdn+" "+fqdn+" "+ip+" "+secret)),
	}
	m := NewSessionEstablishmentRequest(seid, 45, ie.NewCreatePDR(ies...), ie.NewCause(1))
	if _, err := m.Marshal(); err != nil {
		t.Fatal(err)
	}
	generic := NewGeneric(m.Type, seid, 45, ies...)
	if generic.MessageTypeName() != "Session Establishment Request" || (*Generic)(nil).MessageTypeName() != "" {
		t.Fatal(generic)
	}
	var buf bytes.Buffer
	if err := WriteSummary(&buf, m, SummaryOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"Session Establishment Request", "SEID: <redacted>", "\n  CreatePDR(1)[children=5]", "\n    UserID(141)[len=", "Cause(19)=Request accepted (success)"} {
		if !strings.Contains(buf.String(), part) {
			t.Fatalf("missing %q in %s", part, buf.String())
		}
	}
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("frame", "header", m.Header, "typed", m, "generic", generic)
	for _, i := range ies {
		logger.Info("value", "ie", i)
		buf.WriteString(i.String())
	}
	for _, part := range []string{`"type":50`, `"name":"Session Establishment Request"`, `"version":1`, `"seq":45`, `"has_seid":true`, `"fo":false`, `"mp":false`, `"priority":0`, `"ie_count":2`, `"ie_count":5`, `"enterprise_id":77`} {
		if !strings.Contains(buf.String(), part) {
			t.Fatalf("missing %s in %s", part, buf.String())
		}
	}
	all := buf.String() + m.String() + generic.String() + m.Header.String()
	for _, s := range []string{imsi, imei, msisdn, ip, "private", "987654321012345678", "1234567890", secret, "key-id", `"seid"`, `"payload"`} {
		if strings.Contains(all, s) {
			t.Fatalf("leaked %q", s)
		}
	}
	for _, i := range ies {
		if strings.Contains(all, base64.StdEncoding.EncodeToString(i.Payload)) || strings.Contains(all, hex.EncodeToString(i.Payload)) {
			t.Fatal("payload exposed")
		}
	}
}

type summaryWriter struct{}

func (summaryWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestSummaryLimits(t *testing.T) {
	group := ie.NewCreatePDR(ie.NewPDI(ie.NewPDRID(1)))
	m := NewSessionModificationRequest(4, 5, group, ie.NewCause(1))
	var buf bytes.Buffer
	for _, o := range []SummaryOptions{{MaxDepth: 1}, {MaxIEs: 2}, {MaxBytes: 32}, {MaxBytes: 160}} {
		buf.Reset()
		if err := WriteSummary(&buf, m, o); err != nil || !strings.HasSuffix(buf.String(), "... (truncated)\n") || o.MaxBytes > 0 && buf.Len() > o.MaxBytes {
			t.Fatal(o, buf.String(), err)
		}
	}
	for n := 1; n < 256; n++ {
		buf.Reset()
		if err := WriteSummary(&buf, m, SummaryOptions{MaxBytes: n}); err != nil || buf.Len() > n || buf.Len() == 0 {
			t.Fatal(n, err)
		}
	}
	group.ChildIEs = []*ie.IE{group}
	buf.Reset()
	if err := WriteSummary(&buf, m, SummaryOptions{}); err != nil || strings.Count(buf.String(), "CreatePDR(") != 4 || !strings.Contains(buf.String(), "truncated") {
		t.Fatal(buf.String(), err)
	}
	if err := WriteSummary(summaryWriter{}, m, SummaryOptions{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := WriteSummary(io.Discard, (*Generic)(nil), SummaryOptions{}); !errors.Is(err, ErrNilMessage) {
		t.Fatal(err)
	}
}

// TestMessageDiagnosticLength compares typed and generic summaries with the wire length.
func TestMessageDiagnosticLength(t *testing.T) {
	stamp := ie.NewRecoveryTimeStamp(time.Unix(0, 0))
	heartbeat := NewHeartbeatRequest(1, stamp)
	generic := NewGeneric(MsgTypeHeartbeatRequest, 0, 1, stamp)
	for _, m := range []interface {
		Message
		String() string
		slog.LogValuer
	}{heartbeat, generic} {
		var buf bytes.Buffer
		if err := WriteSummary(&buf, m, SummaryOptions{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(m.String(), "Length: 12,") || !strings.Contains(buf.String(), "Length: 12,") {
			t.Errorf("%T: %s, %s", m, m.String(), buf.String())
		}
		buf.Reset()
		slog.New(slog.NewJSONHandler(&buf, nil)).Info("wire", "frame", m)
		if !strings.Contains(buf.String(), `"len":12,`) {
			t.Errorf("%T: %s", m, buf.String())
		}
	}
	if heartbeat.Header.Payload != nil || !strings.Contains(heartbeat.Header.String(), "Length: 4,") {
		t.Fatal(heartbeat.Header)
	}
}

// TestSummaryNilWriter verifies the documented failure for a missing writer.
func TestSummaryNilWriter(t *testing.T) {
	if err := WriteSummary(nil, NewHeartbeatRequest(1), SummaryOptions{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
}
