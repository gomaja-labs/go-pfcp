package ie_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/gomaja-labs/go-pfcp/ie"
	"github.com/gomaja-labs/go-pfcp/message"
)

func TestBuilderOwnership(t *testing.T) {
	children := make([]*ie.IE, 1000)
	for n := range children {
		children[n] = ie.NewURRID(uint32(n))
	}
	var b ie.Builder
	if b.Grouped(ie.CreatePDR).ChildIEs == nil {
		t.Fatal("empty group lost its child list")
	}
	for _, reserve := range []bool{false, true} {
		if reserve {
			b.Grow(len(children))
		}
		for _, c := range children {
			b.Add(nil, c)
		}
		g := b.Grouped(ie.CreatePDR)
		b.Add(children[1:]...)
		m := message.NewGeneric(200, 1, 1)
		m.OtherIEs = b.Take()
		b.Add(children[0])
		if !slices.Equal(g.ChildIEs, children) || !slices.Equal(m.OtherIEs, children[1:]) || len(b.Take()) != 1 {
			t.Fatal("transferred children changed")
		}
		got, err := g.Marshal()
		want, e := ie.NewCreatePDR(children...).Marshal()
		if err != nil || e != nil || !bytes.Equal(got, want) {
			t.Fatal("group encoding", err, e)
		}
	}
	// A detached group still supports independent edits after a shallow copy.
	b.Grow(3)
	b.Add(children[0])
	g := b.Grouped(ie.CreatePDR)
	other := *g
	if err := g.Add(children[1]); err != nil {
		t.Fatal(err)
	}
	if err := other.Add(children[2]); err != nil {
		t.Fatal(err)
	}
	if g.ChildIEs[1] != children[1] || other.ChildIEs[1] != children[2] {
		t.Fatal("Add overwrote shared storage")
	}

	var result *ie.IE
	if n := testing.AllocsPerRun(30, func() {
		var builder ie.Builder
		builder.Grow(len(children))
		for _, child := range children {
			builder.Add(child)
		}
		result = builder.Grouped(ie.CreatePDR)
	}); n > 2 || len(result.ChildIEs) != len(children) {
		t.Fatalf("reserved builder: %v allocations", n)
	}
}

func TestGroupedFieldsCompactChildren(t *testing.T) {
	id, urr, extra := ie.NewPDRID(1), ie.NewURRID(2), ie.NewCause(1)
	f := ie.CreatePDRFields{PDRID: id, URRID: []*ie.IE{nil, urr}, OtherIEs: []*ie.IE{nil, extra, nil}}
	var g *ie.IE
	if n := testing.AllocsPerRun(50, func() { g = f.IE() }); n > 2 {
		t.Fatalf("group and list took %v allocations", n)
	}
	f.URRID[1], f.OtherIEs[1] = nil, nil
	if cap(g.ChildIEs) != 3 || !slices.Equal(g.ChildIEs, []*ie.IE{id, urr, extra}) {
		t.Fatal("child list is not compact and independent")
	}
	if (&ie.CreatePDRFields{}).IE().ChildIEs == nil {
		t.Fatal("nil empty list")
	}

	// The error occurrence includes named children but ignores nil extras.
	f.OtherIEs = []*ie.IE{nil, ie.New(ie.PDRID, make([]byte, 65536)), nil}
	var enc *ie.EncodeError
	if err := f.MarshalTo(nil); !errors.As(err, &enc) || enc.Occurrence != 1 || enc.Type != ie.PDRID {
		t.Fatal(err)
	}
}
