package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Management modes for a Managed list.
const (
	// ManagedMerge changes only the listed items and leaves others alone.
	ManagedMerge = "merge"
	// ManagedFull makes the device hold exactly the listed items; others are removed.
	ManagedFull = "full"
)

// Managed is a list whose removal semantics are explicit. In a file it is
// written either as a plain list (merge semantics) or as
// {managed: full|merge, items: [...]}.
type Managed[T any] struct {
	Managed string `json:"managed,omitempty" enum:"full|merge"`
	Items   []T    `json:"items,omitempty"`
}

// Mode returns the effective management mode (merge when unset).
func (m Managed[T]) Mode() string {
	if m.Managed == "" {
		return ManagedMerge
	}
	return m.Managed
}

// Len returns the number of items.
func (m Managed[T]) Len() int { return len(m.Items) }

// managedMarker lets reflection-based code recognise Managed types.
func (Managed[T]) managedMarker() {}

// UnmarshalJSON accepts a plain list or the {managed, items} object.
// Unknown keys are rejected.
func (m *Managed[T]) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '[' {
		m.Managed = ""
		return json.Unmarshal(b, &m.Items)
	}
	type plain Managed[T]
	var p plain
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return fmt.Errorf("managed list: %w", err)
	}
	*m = Managed[T](p)
	return nil
}
