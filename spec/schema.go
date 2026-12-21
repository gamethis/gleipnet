package spec

import (
	"encoding/json"
	"reflect"
	"strings"
)

// JSONSchema returns the JSON Schema (draft 2020-12) for a ConfigSet,
// generated from the Go types so it can never drift from what Load accepts.
func JSONSchema() []byte {
	g := &schemaGen{defs: map[string]any{}}
	root := g.object(reflect.TypeOf(ConfigSet{}))
	root["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	root["$id"] = "https://gamethis.github.io/gleipnet/schema/" + SchemaVersion + "/configset.json"
	root["title"] = "Gleipnet ConfigSet " + SchemaVersion
	root["$defs"] = g.defs
	b, _ := json.MarshalIndent(root, "", "  ") // map of plain values: cannot fail
	return b
}

type schemaGen struct {
	defs map[string]any
}

func (g *schemaGen) typeSchema(t reflect.Type, f *FieldInfo) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var s map[string]any
	switch {
	case t.Kind() == reflect.Interface:
		s = map[string]any{}
	case t.Kind() == reflect.Struct && t.Implements(managedIface):
		items, _ := t.FieldByName("Items")
		elem := g.typeSchema(items.Type.Elem(), nil)
		s = map[string]any{"oneOf": []any{
			map[string]any{"type": "array", "items": elem},
			map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"properties": map[string]any{
					"managed": map[string]any{"type": "string", "enum": []string{ManagedFull, ManagedMerge}},
					"items":   map[string]any{"type": "array", "items": elem},
				},
			},
		}}
	case t.Kind() == reflect.Struct:
		name := t.Name()
		if _, ok := g.defs[name]; !ok {
			g.defs[name] = true // reserve to stop recursion
			g.defs[name] = g.object(t)
		}
		s = map[string]any{"$ref": "#/$defs/" + name}
	case t.Kind() == reflect.Slice:
		s = map[string]any{"type": "array", "items": g.typeSchema(t.Elem(), f)}
		return s
	case t.Kind() == reflect.Map:
		s = map[string]any{"type": "object", "additionalProperties": g.typeSchema(t.Elem(), nil)}
	case t.Kind() == reflect.String:
		s = map[string]any{"type": "string"}
	case t.Kind() == reflect.Bool:
		s = map[string]any{"type": "boolean"}
	case t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64:
		s = map[string]any{"type": "number"}
	default:
		s = map[string]any{"type": "integer"}
	}
	if f != nil {
		if f.Enum != "" {
			s["enum"] = enumValues(f.Enum, t)
		}
		if f.Format != "" {
			s["x-gleipnet-format"] = f.Format
		}
		if f.Secret {
			s["x-gleipnet-secret"] = true
		}
	}
	return s
}

func enumValues(enum string, t reflect.Type) []any {
	parts := strings.Split(enum, "|")
	out := make([]any, len(parts))
	for i, p := range parts {
		out[i] = p
		if t.Kind() != reflect.String {
			n := json.Number(p)
			out[i] = n
		}
	}
	return out
}

func (g *schemaGen) object(t reflect.Type) map[string]any {
	props := map[string]any{}
	var req []string
	for _, f := range FieldsOf(t) {
		f := f
		props[f.Name] = g.typeSchema(f.Type, &f)
		if f.Required {
			req = append(req, f.Name)
		}
	}
	o := map[string]any{"type": "object", "additionalProperties": false, "properties": props}
	if len(req) > 0 {
		o["required"] = req
	}
	return o
}
