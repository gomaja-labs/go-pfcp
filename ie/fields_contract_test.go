package ie_test

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
)

type handwrittenFields interface {
	bufferEncoder
	Marshal() ([]byte, error)
	UnmarshalBinary([]byte) error
}

// Cover the 65 audited encoders and the media distribution address added
// in TS 29.244 V20.2.0 clause 8.2.288. SDF multiplexed media is nested.
func TestHandwrittenFieldsContracts(t *testing.T) {
	for _, f := range []handwrittenFields{
		&ie.AlternativeSMFIPAddressFields{},
		&ie.CTAGFields{},
		&ie.CPIPAddressFields{},
		&ie.CPPFCPEntityIPAddressFields{},
		&ie.DLFlowLevelMarkingFields{},
		&ie.DNSQueryResponseFilterFields{},
		&ie.DownlinkDataServiceInformationFields{},
		&ie.DroppedDLTrafficThresholdFields{},
		&ie.DSCPToPPIMappingInformationFields{},
		&ie.FSEIDFields{},
		&ie.FTEIDFields{},
		&ie.HeaderEnrichmentFields{},
		&ie.HPLMNSNSSAIFields{},
		&ie.IPAddressAndPortNumberReplacementFields{},
		&ie.IPMulticastAddressFields{},
		&ie.KeyIDAndSharedSecretOWAMPOrTWAMPFields{},
		&ie.L2TPUserAuthenticationFields{},
		&ie.LinkSpecificMultipathIPAddressFields{},
		&ie.LocalIngressTunnelFields{},
		&ie.MACAddressesDetectedFields{},
		&ie.MACAddressesRemovedFields{},
		&ie.MACAddressFields{},
		&ie.MappedN6IPAddressFields{},
		&ie.MBSSessionIdentifierFields{},
		&ie.MeasurementEndpointAddressFields{},
		&ie.MediaDistributionFunctionalityIPAddressFields{},
		&ie.MoQRelayIPAddressFields{},
		&ie.MPQUICAddressInformationFields{},
		&ie.MPTCPAddressInformationFields{},
		&ie.MulticastTransportInformationFields{},
		&ie.N6DelayMeasurementInformationFields{},
		&ie.N6JitterMeasurementFields{},
		&ie.N6RoutingInformationFields{},
		&ie.NumberOfUEIPAddressesFields{},
		&ie.OffendingIEInformationFields{},
		&ie.OnPathN6ConnectionInformationFields{},
		&ie.OuterHeaderCreationFields{},
		&ie.PacketDelayThresholdsFields{},
		&ie.PacketRateStatusFields{},
		&ie.PacketRateFields{},
		&ie.PFDContentsFields{},
		&ie.PMFAddressInformationFields{},
		&ie.PMFControlInformationFields{},
		&ie.QoSMonitoringMeasurementFields{},
		&ie.RedirectInformationFields{},
		&ie.RemoteGTPUPeerFields{},
		&ie.ReportingSuggestionInfoFields{},
		&ie.ReportingThresholdsFields{},
		&ie.RTPHeaderExtensionAdditionalInformationFields{},
		&ie.STAGFields{},
		&ie.SCONEThroughputAdviceFields{},
		&ie.SDFFilterFields{},
		&ie.SDFMultiplexedMedia{},
		&ie.SourceIPAddressFields{},
		&ie.SubsequentVolumeQuotaFields{},
		&ie.SubsequentVolumeThresholdFields{},
		&ie.ThresholdsFields{},
		&ie.TraceInformationFields{},
		&ie.TrafficParameterThresholdFields{},
		&ie.UEIPAddressFields{},
		&ie.UELevelMeasurementsConfigurationFields{},
		&ie.UserIDFields{},
		&ie.VendorSpecificNodeReportTypeFields{},
		&ie.VolumeMeasurementFields{},
		&ie.VolumeQuotaFields{},
		&ie.VolumeThresholdFields{},
	} {
		typ := reflect.TypeOf(f).Elem()
		name := typ.Name()
		t.Run(name, func(t *testing.T) {
			var payload []byte
			if name == "SDFMultiplexedMedia" {
				payload = []byte{1, 0, 0, 0, 1}
			} else {
				entry, ok := constructors["New"+strings.TrimSuffix(name, "Fields")]
				if !ok {
					t.Fatal("missing IE constructor")
				}
				item := callConstructor(entry)[0].Interface().(*ie.IE)
				if _, err := item.Marshal(); err != nil {
					t.Fatal(err)
				}
				payload = item.Payload
			}
			if err := f.UnmarshalBinary(payload); err != nil {
				t.Fatal(err)
			}
			want, err := f.Marshal()
			if err != nil || !bytes.Equal(want, payload) {
				t.Fatalf("round trip %x, want %x, error %v", want, payload, err)
			}
			n := f.MarshalLen()
			if n != len(want) || n == 0 {
				t.Fatalf("MarshalLen %d, wire length %d", n, len(want))
			}
			if allocs := testing.AllocsPerRun(25, func() { _ = f.MarshalLen() }); allocs != 0 {
				t.Errorf("MarshalLen allocated %v times", allocs)
			}
			for _, short := range [][]byte{nil, bytes.Repeat([]byte{0x55}, n-1)} {
				before := bytes.Clone(short)
				if err := f.MarshalTo(short); !errors.Is(err, io.ErrShortBuffer) || !bytes.Equal(short, before) {
					t.Fatalf("short buffer %d: %v, bytes %x", len(short), err, short)
				}
			}
			dst := bytes.Repeat([]byte{0x55}, n+1)
			if err := f.MarshalTo(dst); err != nil || !bytes.Equal(dst[:n], want) || dst[n] != 0x55 {
				t.Fatalf("MarshalTo %x, error %v", dst, err)
			}
			// Decode from separate storage so a mutation of a borrowed slice
			// cannot change the snapshot. Include a sentinel to catch partial writes.
			populated := func() handwrittenFields {
				t.Helper()
				v := reflect.New(typ)
				receiver := v.Interface().(handwrittenFields)
				if err := receiver.UnmarshalBinary(bytes.Clone(payload)); err != nil {
					t.Fatal(err)
				}
				for j := 0; j < typ.NumField(); j++ {
					field := v.Elem().Field(j)
					if field.CanSet() && field.CanUint() {
						field.SetUint(field.Uint() ^ 1)
						break
					}
				}
				return receiver
			}
			snapshot := populated()
			for k := 0; k < n; k++ {
				var truncated []byte
				if k > 0 {
					truncated = payload[:k:k]
				}
				receiver := populated()
				if err := receiver.UnmarshalBinary(truncated); err == nil {
					if k == 0 {
						t.Fatal("accepted nil")
					}
					// A complete optional prefix is itself a legal value.
					continue
				}
				if !reflect.DeepEqual(receiver, snapshot) {
					t.Fatalf("prefix %d changed receiver: %#v, want %#v", k, receiver, snapshot)
				}
			}
		})
	}
}
