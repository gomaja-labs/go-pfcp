package message

import (
	"bytes"
	"io"
	"log/slog"
	"strings"

	"github.com/gomaja-labs/go-pfcp/ie"
)

// LogValue returns header metadata without payloads or session identifiers.
func (h *Header) LogValue() slog.Value {
	return h.logValueWithLen(h.MarshalLen() - 4)
}

func (h *Header) logValueWithLen(wireLen int) slog.Value {
	if h == nil {
		return slog.Value{}
	}
	return slog.GroupValue(
		slog.Int("type", int(h.Type)), slog.String("name", MessageTypeName(h.Type)),
		slog.Int("version", h.Version()), slog.Uint64("seq", uint64(h.SequenceNumber)),
		slog.Int("len", wireLen), slog.Bool("has_seid", h.HasSEID()),
		slog.Bool("fo", h.HasFO()), slog.Bool("mp", h.HasMP()), slog.Int("priority", int(h.MP())),
	)
}

func countIEs(ies []*ie.IE) int {
	n := 0
	for _, i := range ies {
		if i != nil {
			n++
		}
	}
	return n
}

// A message's Header.Payload holds the received ordering template. Current
// IEs determine Length (TS 29.244 V20.2.0 clause 7.2.2.4.1).
func messageWireLen(m Message) int {
	if n := m.MarshalLen(); n >= 8 {
		return n - 4
	}
	return 0
}

func messageLog(h *Header, wireLen, n int) slog.Value {
	return slog.GroupValue(slog.Any("header", h.logValueWithLen(wireLen)), slog.Int("ie_count", n))
}

// SummaryOptions bounds a diagnostic tree. Nonpositive limits use defaults.
type SummaryOptions struct {
	// MaxDepth counts IE levels, starting at one for top-level IEs. Default 4.
	MaxDepth int
	// MaxIEs limits the total number of IEs shown. Default 64.
	MaxIEs int
	// MaxBytes includes any truncation marker. Default 8192.
	MaxBytes int
}

// WriteSummary writes a bounded, indented summary of the header and current
// IEs in wire order. It omits identifiers and payloads, except for Cause.
// A truncated summary ends with "... (truncated)" or its prefix if necessary.
// WriteSummary returns io.ErrShortWrite if w is nil.
func WriteSummary(w io.Writer, m Message, opts SummaryOptions) error {
	if w == nil {
		return io.ErrShortWrite
	}
	v, ok := m.(interface{ messageHeader() *Header })
	if !ok || v.messageHeader() == nil {
		return ErrNilMessage
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 4
	}
	if opts.MaxIEs <= 0 {
		opts.MaxIEs = 64
	}
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 8192
	}
	var buf bytes.Buffer
	line := func(depth int, s string) bool {
		if len(s)+1+2*depth > opts.MaxBytes-buf.Len() {
			return false
		}
		buf.WriteString(strings.Repeat("  ", depth))
		buf.WriteString(s)
		buf.WriteByte('\n')
		return true
	}
	var visit func([]*ie.IE, int) bool
	visit = func(ies []*ie.IE, depth int) bool {
		for _, i := range ies {
			if i == nil {
				continue
			}
			if depth > opts.MaxDepth || opts.MaxIEs == 0 || !line(depth, i.String()) {
				return false
			}
			opts.MaxIEs--
			if len(i.ChildIEs) > 0 && !visit(i.ChildIEs, depth+1) {
				return false
			}
		}
		return true
	}
	if !line(0, v.messageHeader().stringWithLen(messageWireLen(m))) || !visit(OrderedIEs(m), 1) {
		const marker = "... (truncated)\n"
		n := min(len(marker), opts.MaxBytes)
		if room := opts.MaxBytes - n; buf.Len() > room {
			buf.Truncate(bytes.LastIndexByte(buf.Bytes()[:room], '\n') + 1)
		}
		buf.WriteString(marker[:n])
	}
	_, err := buf.WriteTo(w)
	return err
}
