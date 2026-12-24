package message

import (
	"net"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"github.com/gomaja-labs/go-pfcp/ie"
)

func benchSession(modify bool) frameEncoder {
	var ies []*ie.IE
	if !modify {
		ies = append(ies, ie.NewNodeIDAddress(netip.MustParseAddr("192.0.2.1")), ie.NewFSEID(42, net.IPv4(192, 0, 2, 1), nil))
	}
	for id := uint32(1); id <= 4; id++ {
		pdi := ie.NewPDI(ie.NewSourceInterface(0), ie.NewNetworkInstance("example"))
		if modify {
			ies = append(ies, ie.NewUpdatePDR(ie.NewPDRID(uint16(id)), ie.NewPrecedence(id), pdi), ie.NewUpdateFAR(ie.NewFARID(id), ie.NewApplyAction(2)), ie.NewUpdateQER(ie.NewQERID(id)), ie.NewUpdateURR(ie.NewURRID(id)))
		} else {
			ies = append(ies, ie.NewCreatePDR(ie.NewPDRID(uint16(id)), ie.NewPrecedence(id), pdi, ie.NewFARID(id)), ie.NewCreateFAR(ie.NewFARID(id), ie.NewApplyAction(2)), ie.NewCreateQER(ie.NewQERID(id)), ie.NewCreateURR(ie.NewURRID(id)))
		}
	}
	if modify {
		return NewSessionModificationRequest(42, 1, ies...)
	}
	return NewSessionEstablishmentRequest(0, 1, ies...)
}

func benchmarkCodec(b *testing.B, m Message) {
	wire, err := marshalMessage(m.(frameEncoder))
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Marshal", func(b *testing.B) {
		enc := m.(interface{ Marshal() ([]byte, error) })
		for b.Loop() {
			if _, err := enc.Marshal(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("MarshalTo", func(b *testing.B) {
		dst := make([]byte, len(wire))
		for b.Loop() {
			if err := m.MarshalTo(dst); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Parse", func(b *testing.B) {
		for b.Loop() {
			if _, err := Parse(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkHeartbeat(b *testing.B) {
	benchmarkCodec(b, NewHeartbeatRequest(1, ie.NewRecoveryTimeStamp(time.Unix(1700000000, 0))))
}

func BenchmarkSession(b *testing.B) {
	for _, name := range []string{"Establishment", "Modification"} {
		fresh := benchSession(name == "Modification")
		wire, err := marshalMessage(fresh)
		if err != nil {
			b.Fatal(err)
		}
		decoded, err := Parse(wire)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(name+"/Fresh", func(b *testing.B) { benchmarkCodec(b, fresh) })
		b.Run(name+"/Decoded", func(b *testing.B) { benchmarkCodec(b, decoded) })
		switch m := decoded.(type) {
		case *SessionEstablishmentRequest:
			m.CreatePDR = m.CreatePDR[1:]
			m.OtherIEs = append(m.OtherIEs, ie.New(700, []byte{2}))
		case *SessionModificationRequest:
			m.UpdatePDR = m.UpdatePDR[1:]
			m.OtherIEs = append(m.OtherIEs, ie.New(700, []byte{2}))
		}
		b.Run(name+"/Edited", func(b *testing.B) { benchmarkCodec(b, decoded) })
	}
}

func BenchmarkDatagram(b *testing.B) {
	for _, n := range []int{1, 8, 64} {
		ms := make([]Message, n)
		for k := range ms {
			ms[k] = NewSessionModificationRequest(42, uint32(k), ie.NewUpdatePDR(ie.NewPDRID(1), ie.NewPrecedence(1)))
		}
		wire, err := MarshalDatagram(ms...)
		if err != nil {
			b.Fatal(err)
		}
		prefix := strconv.Itoa(n) + "/"
		b.Run(prefix+"MarshalDatagram", func(b *testing.B) {
			for b.Loop() {
				if _, err := MarshalDatagram(ms...); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(prefix+"MarshalDatagramTo", func(b *testing.B) {
			dst := make([]byte, len(wire))
			for b.Loop() {
				if _, err := MarshalDatagramTo(dst, ms...); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(prefix+"ParseDatagram", func(b *testing.B) {
			for b.Loop() {
				if _, err := ParseDatagram(wire); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkMessageDecode(b *testing.B) {
	wire, err := marshalMessage(benchSession(false))
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Borrowed", func(b *testing.B) {
		for b.Loop() {
			if _, err := Parse(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("CopyInput", func(b *testing.B) {
		opts := ParseOptions{IE: ie.DecodeOptions{CopyInput: true}}
		for b.Loop() {
			if _, err := opts.Parse(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("UnmarshalBinary", func(b *testing.B) {
		var dst SessionEstablishmentRequest
		for b.Loop() {
			if err := dst.UnmarshalBinary(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkSessionBundle(b *testing.B) {
	messages := []Message{benchSession(false), benchSession(true)}
	dst := make([]byte, messages[0].MarshalLen()+messages[1].MarshalLen())
	b.Run("MarshalDatagram", func(b *testing.B) {
		for b.Loop() {
			if _, err := MarshalDatagram(messages...); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("MarshalDatagramTo", func(b *testing.B) {
		for b.Loop() {
			if _, err := MarshalDatagramTo(dst, messages...); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkExchange(b *testing.B) {
	accepted := ie.NewCause(ie.CauseRequestAccepted)
	usage := []*ie.IE{ie.NewURRID(1), ie.NewURSEQN(3), ie.NewUsageReportTrigger(1, 0), ie.NewVolumeMeasurement(7, 300, 100, 200, 0, 0, 0)}
	for _, m := range []Message{
		NewHeartbeatResponse(1, ie.NewRecoveryTimeStamp(time.Unix(1700000000, 0))),
		NewSessionEstablishmentResponse(42, 1, ie.NewNodeIDAddress(netip.MustParseAddr("192.0.2.1")), accepted, ie.NewFSEID(7, net.IPv4(192, 0, 2, 1), nil)),
		NewSessionModificationResponse(42, 1, accepted, ie.NewUsageReportWithinSessionModificationResponse(usage...)),
		NewSessionDeletionRequest(42, 1),
		NewSessionDeletionResponse(42, 1, accepted, ie.NewUsageReportWithinSessionDeletionResponse(usage...)),
		NewSessionReportRequest(42, 1, ie.NewReportType(2), ie.NewUsageReportWithinSessionReportRequest(usage...)),
		NewSessionReportResponse(42, 1, accepted),
	} {
		b.Run(MessageTypeName(m.MessageType()), func(b *testing.B) { benchmarkCodec(b, m) })
	}
}
