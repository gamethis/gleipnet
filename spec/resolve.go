package spec

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// ResolvedDevice is a device after its groups have been merged into its intent.
type ResolvedDevice struct {
	Index    int       `json:"index"`
	Target   Target    `json:"target"`
	Facts    *Facts    `json:"facts,omitempty"`
	Firmware *Firmware `json:"firmware,omitempty"`
	Intent   Intent    `json:"intent"`
}

// UndefinedGroupError reports a device that uses a group the set does not define.
type UndefinedGroupError struct {
	Device string
	Index  int
	Group  string
}

func (e *UndefinedGroupError) Error() string {
	return fmt.Sprintf("device %q uses undefined group %q", e.Device, e.Group)
}

// Resolve merges each device's groups (in "use" order) and then the device's
// own intent. Maps merge key by key; lists and scalars are replaced by the
// later source. Devices that reference an undefined group are skipped and
// reported in the returned errors.
func Resolve(cs *ConfigSet) ([]ResolvedDevice, []*UndefinedGroupError) {
	var errs []*UndefinedGroupError
	groups := make(map[string]map[string]any, len(cs.Groups))
	for name, g := range cs.Groups {
		groups[name] = toMap(g)
	}
	out := make([]ResolvedDevice, 0, len(cs.Devices))
	for i, d := range cs.Devices {
		merged := map[string]any{}
		ok := true
		for _, gname := range d.Use {
			g, found := groups[gname]
			if !found {
				errs = append(errs, &UndefinedGroupError{Device: d.Target.Device, Index: i, Group: gname})
				ok = false
				continue
			}
			merged = deepMerge(merged, g)
		}
		if !ok {
			continue
		}
		merged = deepMerge(merged, toMap(d.Intent))
		var intent Intent
		fromMap(merged, &intent)
		out = append(out, ResolvedDevice{Index: i, Target: d.Target, Facts: d.Facts, Firmware: d.Firmware, Intent: intent})
	}
	return out, errs
}

// Hash returns the sha256 of the device's canonical JSON (target, firmware and
// resolved intent; facts excluded because they describe, not request).
func Hash(d ResolvedDevice) string {
	b, _ := CanonicalJSON(struct {
		Target   Target    `json:"target"`
		Firmware *Firmware `json:"firmware,omitempty"`
		Intent   Intent    `json:"intent"`
	}{d.Target, d.Firmware, d.Intent})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// CanonicalJSON encodes v with sorted object keys and no insignificant
// whitespace, so equal values always produce equal bytes.
func CanonicalJSON(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(b, &generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic) // encoding/json sorts map keys
}

func toMap(v any) map[string]any {
	b, _ := json.Marshal(v) // spec types always marshal
	m := map[string]any{}
	_ = json.Unmarshal(b, &m)
	return m
}

func fromMap(m map[string]any, v any) {
	b, _ := json.Marshal(m)
	_ = json.Unmarshal(b, v)
}

func deepMerge(dst, src map[string]any) map[string]any {
	for k, sv := range src {
		if sm, ok := sv.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				dst[k] = deepMerge(dm, sm)
				continue
			}
		}
		dst[k] = sv
	}
	return dst
}
