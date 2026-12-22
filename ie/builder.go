package ie

import "slices"

// Builder collects IE pointers in insertion order with amortized slice growth.
// The zero value is ready to use. Do not copy a Builder after first use.
// Only the list is owned by the builder. The IEs themselves remain shared.
type Builder struct {
	children []*IE
}

// Grow reserves room for n more children. A negative n panics.
func (b *Builder) Grow(n int) {
	if b.children == nil {
		b.children = make([]*IE, 0, n)
		return
	}
	b.children = slices.Grow(b.children, n)
}

// Add appends non-nil IEs. As with NewGroupedIE, validation happens on encode.
func (b *Builder) Add(ies ...*IE) {
	for _, i := range ies {
		if i != nil {
			b.children = append(b.children, i)
		}
	}
}

// Take transfers the non-nil list to the caller and resets the builder.
// The result can be assigned directly to a Generic message's OtherIEs.
func (b *Builder) Take() []*IE {
	children := b.children
	b.children = nil
	if children == nil {
		return []*IE{}
	}
	return children
}

// Grouped transfers the list to a grouped IE and resets the builder.
func (b *Builder) Grouped(typ IEType) *IE {
	return &IE{Type: typ, ChildIEs: b.Take()}
}

func countChildren(ies ...*IE) int {
	n := 0
	for _, i := range ies {
		if i != nil {
			n++
		}
	}
	return n
}
