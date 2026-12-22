package ie

import (
	"fmt"
	"log/slog"
	"strings"
)

// String summarizes an IE without revealing its payload. The only decoded
// value shown is a one-octet Cause (TS 29.244 V20.2.0 clause 8.2.1).
func (i *IE) String() string {
	if i == nil {
		return "<nil>"
	}
	name := i.Type.String()
	if !strings.HasPrefix(name, "IEType(") {
		name += fmt.Sprintf("(%d)", i.Type)
	}
	if i.IsVendorSpecific() {
		name += fmt.Sprintf("[eid=%d]", i.EnterpriseID)
	}
	if i.err != nil {
		return name + "[invalid]"
	}
	if i.ChildIEs != nil {
		return fmt.Sprintf("%s[children=%d]", name, len(i.ChildIEs))
	}
	if i.Type == Cause && len(i.Payload) == 1 {
		return name + "=" + CauseName(i.Payload[0])
	}
	return fmt.Sprintf("%s[len=%d]", name, len(i.Payload))
}

// LogValue returns safe structural metadata and, for Cause, its code and name.
func (i *IE) LogValue() slog.Value {
	if i == nil {
		return slog.Value{}
	}
	a := make([]slog.Attr, 0, 5)
	a = append(a, slog.Int("type", int(i.Type)), slog.String("name", i.Type.String()))
	if i.IsVendorSpecific() {
		a = append(a, slog.Int("enterprise_id", int(i.EnterpriseID)))
	}
	if i.ChildIEs != nil {
		a = append(a, slog.Int("children", len(i.ChildIEs)))
	} else {
		a = append(a, slog.Int("len", len(i.Payload)))
		if i.err == nil && i.Type == Cause && len(i.Payload) == 1 {
			a = append(a, slog.Int("cause", int(i.Payload[0])), slog.String("cause_name", CauseName(i.Payload[0])))
		}
	}
	if i.err != nil {
		a = append(a, slog.Bool("invalid", true))
	}
	return slog.GroupValue(a...)
}
