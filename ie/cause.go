// Copyright go-pfcp authors. All rights reserved.
// Use of this source code is governed by a MIT-style license that can be
// found in the LICENSE file.

package ie

import "fmt"

// TS 29.244 V20.2.0 Table 8.2.1-1.
const (
	// CauseRequestAccepted selects Request Accepted.
	CauseRequestAccepted uint8 = 1
	// CauseMoreUsageReportsToSend selects More Usage Reports To Send.
	CauseMoreUsageReportsToSend uint8 = 2
	// CauseRequestPartiallyAccepted selects Request Partially Accepted.
	CauseRequestPartiallyAccepted uint8 = 3
	// CauseRequestRejected selects Request Rejected.
	CauseRequestRejected uint8 = 64
	// CauseSessionContextNotFound selects Session Context Not Found.
	CauseSessionContextNotFound uint8 = 65
	// CauseMandatoryIEMissing selects Mandatory IE Missing.
	CauseMandatoryIEMissing uint8 = 66
	// CauseConditionalIEMissing selects Conditional IE Missing.
	CauseConditionalIEMissing uint8 = 67
	// CauseInvalidLength selects Invalid Length.
	CauseInvalidLength uint8 = 68
	// CauseMandatoryIEIncorrect selects Mandatory IE Incorrect.
	CauseMandatoryIEIncorrect uint8 = 69
	// CauseInvalidForwardingPolicy selects Invalid Forwarding Policy.
	CauseInvalidForwardingPolicy uint8 = 70
	// CauseInvalidFTEIDAllocationOption selects Invalid FTEID Allocation Option.
	CauseInvalidFTEIDAllocationOption uint8 = 71
	// CauseNoEstablishedPFCPAssociation selects No Established PFCP Association.
	CauseNoEstablishedPFCPAssociation uint8 = 72
	// CauseRuleCreationModificationFailure selects Rule Creation Modification Failure.
	CauseRuleCreationModificationFailure uint8 = 73
	// CausePFCPEntityInCongestion selects PFCP Entity In Congestion.
	CausePFCPEntityInCongestion uint8 = 74
	// CauseNoResourcesAvailable selects No Resources Available.
	CauseNoResourcesAvailable uint8 = 75
	// CauseServiceNotSupported selects Service Not Supported.
	CauseServiceNotSupported uint8 = 76
	// CauseSystemFailure selects System Failure.
	CauseSystemFailure uint8 = 77
	// CauseRedirectionRequested selects Redirection Requested.
	CauseRedirectionRequested uint8 = 78
	// CauseAllDynamicAddressesOccupied selects All Dynamic Addresses Occupied.
	CauseAllDynamicAddressesOccupied uint8 = 79
	// CauseUnknownPredefinedRule selects Unknown Predefined Rule.
	CauseUnknownPredefinedRule uint8 = 80
	// CauseUnknownApplicationID selects Unknown Application ID.
	CauseUnknownApplicationID uint8 = 81
	// CauseL2TPTunnelEstablishmentFailure selects L2 TP Tunnel Establishment Failure.
	CauseL2TPTunnelEstablishmentFailure uint8 = 82
	// CauseL2TPSessionEstablishmentFailure selects L2 TP Session Establishment Failure.
	CauseL2TPSessionEstablishmentFailure uint8 = 83
	// CauseL2TPTunnelRelease selects L2 TP Tunnel Release.
	CauseL2TPTunnelRelease uint8 = 84
	// CauseL2TPSessionRelease selects L2 TP Session Release.
	CauseL2TPSessionRelease uint8 = 85
	// CauseSessionRestorationResourceUnavailable selects Session Restoration Resource Unavailable.
	CauseSessionRestorationResourceUnavailable uint8 = 86
	// CauseL2TPTunnelAuthenticationFailure selects L2 TP Tunnel Authentication Failure.
	CauseL2TPTunnelAuthenticationFailure uint8 = 87
	// CauseL2TPSessionAuthenticationFailure selects L2 TP Session Authentication Failure.
	CauseL2TPSessionAuthenticationFailure uint8 = 88
	// CauseL2TPLNSUnreachable selects L2 TPLNS Unreachable.
	CauseL2TPLNSUnreachable uint8 = 89
	// CausePFDContentsSyntaxError selects PFD Contents Syntax Error.
	CausePFDContentsSyntaxError uint8 = 90
	// CausePFDContentsSemanticsError selects PFD Contents Semantics Error.
	CausePFDContentsSemanticsError uint8 = 91
	// CausePFDApplicationIDUnknown selects PFD Application ID Unknown.
	CausePFDApplicationIDUnknown uint8 = 92
	// CauseUnknownRule reports an unknown rule in a Session Report Response.
	CauseUnknownRule uint8 = 93
)

// NewCause creates a Cause IE. Reserved code zero fails encoding.
func NewCause(cause uint8) *IE {
	if cause == 0 {
		return newInvalidIE(Cause, ErrInvalidValue)
	}
	return newUint8ValIE(Cause, cause)
}

// Cause returns the received code, preserving spare values for NormalizeCause.
func (i *IE) Cause() (uint8, error) {
	if i == nil {
		return 0, ErrIENotFound
	}

	if i.Type != Cause {
		return 0, &InvalidTypeError{Type: i.Type}
	}
	code, err := i.ValueAsUint8()
	if err == nil && code == 0 {
		return 0, &DecodeError{Type: Cause, Err: ErrInvalidValue}
	}
	return code, err
}

// CauseName returns the meaning in 3GPP TS 29.244 V20.2.0 Table 8.2.1-1.
func CauseName(code uint8) string {
	switch code {
	case 0:
		return "Reserved (0)"
	case CauseRequestAccepted:
		return "Request accepted (success)"
	case CauseMoreUsageReportsToSend:
		return "More Usage Report to send"
	case CauseRequestPartiallyAccepted:
		return "Request partially accepted"
	case CauseRequestRejected:
		return "Request rejected (reason not specified)"
	case CauseSessionContextNotFound:
		return "Session context not found"
	case CauseMandatoryIEMissing:
		return "Mandatory IE missing"
	case CauseConditionalIEMissing:
		return "Conditional IE missing"
	case CauseInvalidLength:
		return "Invalid length"
	case CauseMandatoryIEIncorrect:
		return "Mandatory IE incorrect"
	case CauseInvalidForwardingPolicy:
		return "Invalid Forwarding Policy"
	case CauseInvalidFTEIDAllocationOption:
		return "Invalid F-TEID allocation option"
	case CauseNoEstablishedPFCPAssociation:
		return "No established PFCP Association"
	case CauseRuleCreationModificationFailure:
		return "Rule creation/modification Failure"
	case CausePFCPEntityInCongestion:
		return "PFCP entity in congestion"
	case CauseNoResourcesAvailable:
		return "No resources available"
	case CauseServiceNotSupported:
		return "Service not supported"
	case CauseSystemFailure:
		return "System failure"
	case CauseRedirectionRequested:
		return "Redirection Requested"
	case CauseAllDynamicAddressesOccupied:
		return "All dynamic addresses are occupied"
	case CauseUnknownPredefinedRule:
		return "Unknown Pre-defined Rule"
	case CauseUnknownApplicationID:
		return "Unknown Application ID"
	case CauseL2TPTunnelEstablishmentFailure:
		return "L2TP tunnel Establishment failure"
	case CauseL2TPSessionEstablishmentFailure:
		return "L2TP session Establishment failure"
	case CauseL2TPTunnelRelease:
		return "L2TP tunnel release"
	case CauseL2TPSessionRelease:
		return "L2TP session release"
	case CauseSessionRestorationResourceUnavailable:
		return "PFCP session restoration failure due to requested resource not available"
	case CauseL2TPTunnelAuthenticationFailure:
		return "L2TP tunnel Establishment failure – Tunnel Auth Failure"
	case CauseL2TPSessionAuthenticationFailure:
		return "L2TP Session Establishment failure – Session Auth Failure"
	case CauseL2TPLNSUnreachable:
		return "L2TP tunnel Establishment failure – LNS not reachable"
	case CausePFDContentsSyntaxError:
		return "PFD Contents Syntax Error"
	case CausePFDContentsSemanticsError:
		return "PFD Contents Semantics Error"
	case CausePFDApplicationIDUnknown:
		return "PFD Application Id Unknown"
	case CauseUnknownRule:
		return "Unknown Rule"
	}
	if code < 64 {
		return fmt.Sprintf("Spare acceptance (%d)", code)
	}
	return fmt.Sprintf("Spare rejection (%d)", code)
}

// NormalizeCause interprets unrecognized cause values on receipt according to
// 3GPP TS 29.244 V20.2.0 Table 8.2.1-1, notes 1 and 2.
func NormalizeCause(code uint8) (uint8, error) {
	switch {
	case code == 0:
		return 0, ErrInvalidValue
	case code > CauseRequestPartiallyAccepted && code < CauseRequestRejected:
		return CauseRequestAccepted, nil
	case code > CauseUnknownRule:
		return CauseRequestRejected, nil
	default:
		return code, nil
	}
}
