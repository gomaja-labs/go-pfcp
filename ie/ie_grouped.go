package ie

import "slices"

// Add appends non-nil children to a grouped IE. A raw payload is parsed first.
// If that payload is malformed, it returns an error and leaves the IE unchanged.
// Appending does not overwrite a backing array shared with a copied IE.
// For incremental construction of a new group, use Builder instead.
func (i *IE) Add(ies ...*IE) error {
	if i == nil {
		return ErrIENotFound
	}

	if !i.IsGrouped() && i.ChildIEs == nil {
		return ErrInvalidType
	}
	children, err := i.ValueAsGrouped()
	if err != nil {
		return err
	}
	b := Builder{children: slices.Clip(children)}
	b.Grow(countChildren(ies...))
	b.Add(ies...)
	i.ChildIEs, i.Payload = b.Take(), nil
	return nil
}

// Remove removes all children of typ from a grouped IE. A raw payload is parsed
// first; a malformed payload returns an error and leaves the IE unchanged.
func (i *IE) Remove(typ IEType) error {
	if i == nil {
		return ErrIENotFound
	}

	if !i.IsGrouped() && i.ChildIEs == nil {
		return ErrInvalidType
	}
	children, err := i.ValueAsGrouped()
	if err != nil {
		return err
	}
	kept := make([]*IE, 0, len(children))
	for _, child := range children {
		if child != nil && child.Type != typ {
			kept = append(kept, child)
		}
	}
	i.ChildIEs, i.Payload = kept, nil
	return nil
}

// FindByType returns the first child with the requested type.
func (i *IE) FindByType(typ IEType) (*IE, error) {
	if i == nil {
		return nil, ErrIENotFound
	}
	if !i.IsGrouped() && i.ChildIEs == nil {
		return nil, ErrInvalidType
	}
	children, err := i.ValueAsGrouped()
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		if child != nil && child.Type == typ {
			return child, nil
		}
	}
	return nil, ErrIENotFound
}
