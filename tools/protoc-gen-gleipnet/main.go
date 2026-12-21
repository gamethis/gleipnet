// Command protoc-gen-gleipnet generates Gleipnet's config model from the
// proto files in proto/gleipnet/config (ADR-0013).
//
// Mode "spec" (default) writes plain Go structs with the struct tags that
// package spec's strict loader, schema generator and validator read: json,
// req, enum, fmt, key and secret. The generated code imports nothing, so the
// public library does not depend on the protobuf runtime.
//
// Mode "glossary" writes the glossary page for the docs site from the proto
// comments: one entry for every message, field, enum and enum value.
package main

import (
	"flag"
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/gamethis/gleipnet/tools/protoc-gen-gleipnet/optionspb"
)

const configPackage = "gleipnet.config.v1"

func main() {
	var flags flag.FlagSet
	mode := flags.String("mode", "spec", "spec | glossary")
	protogen.Options{ParamFunc: flags.Set}.Run(func(p *protogen.Plugin) error {
		p.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)
		var files []*protogen.File
		for _, f := range p.Files {
			if f.Generate && string(f.Desc.Package()) == configPackage {
				files = append(files, f)
			}
		}
		switch *mode {
		case "spec":
			for _, f := range files {
				if err := genSpec(p, f); err != nil {
					return err
				}
			}
			return nil
		case "glossary":
			return genGlossary(p, files)
		}
		return fmt.Errorf("unknown mode %q", *mode)
	})
}

func rules(f *protogen.Field) *optionspb.FieldRules {
	opts, _ := f.Desc.Options().(*descriptorpb.FieldOptions)
	if opts == nil {
		return &optionspb.FieldRules{}
	}
	r, _ := proto.GetExtension(opts, optionspb.E_Field).(*optionspb.FieldRules)
	if r == nil {
		return &optionspb.FieldRules{}
	}
	return r
}

// yamlValues returns the YAML spellings of an enum's values, skipping the
// zero "unspecified" value.
func yamlValues(e *protogen.Enum) []string {
	var out []string
	for _, v := range e.Values {
		if v.Desc.Number() == 0 {
			continue
		}
		out = append(out, yamlValue(v))
	}
	return out
}

func yamlValue(v *protogen.EnumValue) string {
	opts, _ := v.Desc.Options().(*descriptorpb.EnumValueOptions)
	if opts != nil {
		if r, _ := proto.GetExtension(opts, optionspb.E_Value).(*optionspb.EnumValueRules); r != nil && r.GetYaml() != "" {
			return r.GetYaml()
		}
	}
	return strings.ToLower(string(v.Desc.Name()))
}

func jsonName(f *protogen.Field) string {
	if n := rules(f).GetName(); n != "" {
		return n
	}
	return string(f.Desc.Name())
}

func goField(f *protogen.Field) string {
	if r := rules(f); r.GetGoName() != "" {
		return r.GetGoName()
	}
	return GoFieldName(string(f.Desc.Name()))
}

func isValue(m *protogen.Message) bool {
	return m != nil && m.Desc.FullName() == "google.protobuf.Value"
}

// elemType is the Go type of one value of the field (ignoring list/map).
func elemType(f *protogen.Field, kind protoreflect.Kind, msg *protogen.Message, embed bool) string {
	switch kind {
	case protoreflect.StringKind, protoreflect.EnumKind:
		return "string"
	case protoreflect.BoolKind:
		return "bool"
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return "int"
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return "int64"
	case protoreflect.DoubleKind, protoreflect.FloatKind:
		return "float64"
	case protoreflect.MessageKind:
		if isValue(msg) {
			return "any"
		}
		if embed {
			return msg.GoIdent.GoName
		}
		return "*" + msg.GoIdent.GoName
	}
	panic(fmt.Sprintf("%s: unsupported kind %v", f.Desc.FullName(), kind))
}

func goType(f *protogen.Field) string {
	r := rules(f)
	switch {
	case f.Desc.IsMap():
		v := f.Message.Fields[1]
		return "map[string]" + elemType(v, v.Desc.Kind(), v.Message, true)
	case f.Desc.IsList():
		e := elemType(f, f.Desc.Kind(), f.Message, true)
		if r.GetManaged() {
			return "Managed[" + e + "]"
		}
		return "[]" + e
	case f.Desc.HasOptionalKeyword():
		return "*" + elemType(f, f.Desc.Kind(), f.Message, true)
	}
	return elemType(f, f.Desc.Kind(), f.Message, r.GetEmbed())
}

func tags(f *protogen.Field) string {
	r := rules(f)
	name := jsonName(f)
	if !r.GetRequired() && !r.GetKeepZero() {
		name += ",omitempty"
	}
	parts := []string{fmt.Sprintf("json:%q", name)}
	if r.GetRequired() {
		parts = append(parts, `req:"true"`)
	}
	if f.Enum != nil {
		parts = append(parts, fmt.Sprintf("enum:%q", strings.Join(yamlValues(f.Enum), "|")))
	}
	if r.GetIntEnum() != "" {
		parts = append(parts, fmt.Sprintf("enum:%q", r.GetIntEnum()))
	}
	if r.GetFmt() != "" {
		parts = append(parts, fmt.Sprintf("fmt:%q", r.GetFmt()))
	}
	if r.GetKey() {
		parts = append(parts, `key:"true"`)
	}
	if r.GetSecret() {
		parts = append(parts, `secret:"true"`)
	}
	return "`" + strings.Join(parts, " ") + "`"
}

func genSpec(p *protogen.Plugin, f *protogen.File) error {
	base := f.GeneratedFilenamePrefix[strings.LastIndex(f.GeneratedFilenamePrefix, "/")+1:]
	g := p.NewGeneratedFile(base+".gen.go", f.GoImportPath)
	g.P("// Code generated by protoc-gen-gleipnet from ", f.Desc.Path(), ". DO NOT EDIT.")
	g.P()
	g.P("package ", f.GoPackageName)
	for _, m := range f.Messages {
		if hasNested(m) || len(m.Enums) > 0 || hasRealOneof(m) {
			return fmt.Errorf("%s: nested types and oneofs are not supported", m.Desc.FullName())
		}
		g.P()
		g.P(strings.TrimRight(m.Comments.Leading.String(), "\n"))
		g.P("type ", m.GoIdent.GoName, " struct {")
		for _, fl := range m.Fields {
			if c := strings.TrimRight(fl.Comments.Leading.String(), "\n"); c != "" {
				g.P(c)
			}
			g.P(goField(fl), " ", goType(fl), " ", tags(fl))
		}
		g.P("}")
	}
	return nil
}

func genGlossary(p *protogen.Plugin, files []*protogen.File) error {
	g := p.NewGeneratedFile("glossary.md", "")
	msgs := map[string]*protogen.Message{}
	for _, f := range files {
		for _, m := range f.Messages {
			msgs[m.GoIdent.GoName] = m
		}
	}
	names := make([]string, 0, len(msgs))
	for n := range msgs {
		names = append(names, n)
	}
	sort.Strings(names)
	g.P("---")
	g.P("title: Glossary")
	g.P("---")
	g.P()
	g.P("<!-- Generated by protoc-gen-gleipnet from proto/gleipnet/config. Do not edit; run task generate. -->")
	g.P()
	g.P("# Glossary")
	g.P()
	g.P("Every object and field a gleip config file can hold, with its meaning.")
	g.P("Objects are listed alphabetically; field names are the keys you write in YAML.")
	g.P()
	for _, n := range names {
		g.P("- [", n, "](#", strings.ToLower(n), ")")
	}
	for _, n := range names {
		m := msgs[n]
		g.P()
		g.P("## ", n)
		g.P()
		g.P(text(m.Comments.Leading))
		g.P()
		g.P("| Field | Type | Required | Meaning |")
		g.P("| --- | --- | --- | --- |")
		for _, fl := range m.Fields {
			req := ""
			if rules(fl).GetRequired() {
				req = "yes"
			}
			g.P("| `", jsonName(fl), "` | ", cell(typeLabel(fl)), " | ", req, " | ", cell(text(fl.Comments.Leading)), " |")
		}
		for _, fl := range m.Fields {
			if fl.Enum == nil {
				continue
			}
			g.P()
			g.P("Values of `", jsonName(fl), "`:")
			g.P()
			for _, v := range fl.Enum.Values {
				if v.Desc.Number() == 0 {
					continue
				}
				g.P("- `", yamlValue(v), "` — ", strings.ReplaceAll(text(v.Comments.Leading), "\n", " "))
			}
		}
	}
	return nil
}

func typeLabel(f *protogen.Field) string {
	r := rules(f)
	base := ""
	switch {
	case f.Desc.IsMap():
		v := f.Message.Fields[1]
		if v.Message != nil && !isValue(v.Message) {
			base = "map of [" + v.Message.GoIdent.GoName + "](#" + strings.ToLower(v.Message.GoIdent.GoName) + ")"
		} else {
			base = "map of " + v.Desc.Kind().String()
		}
		return base
	case f.Message != nil && !isValue(f.Message):
		base = "[" + f.Message.GoIdent.GoName + "](#" + strings.ToLower(f.Message.GoIdent.GoName) + ")"
	case isValue(f.Message):
		base = "any value"
	case f.Enum != nil:
		base = "one of " + strings.Join(quoted(yamlValues(f.Enum)), ", ")
	case r.GetIntEnum() != "":
		base = "one of " + strings.ReplaceAll(r.GetIntEnum(), "|", ", ")
	default:
		base = strings.TrimSuffix(strings.TrimSuffix(f.Desc.Kind().String(), "32"), "64")
	}
	if r.GetFmt() != "" {
		base += " (" + r.GetFmt() + ")"
	}
	if r.GetSecret() {
		base += ", secret reference"
	}
	switch {
	case f.Desc.IsList() && r.GetManaged():
		return "managed list of " + base
	case f.Desc.IsList():
		return "list of " + base
	}
	return base
}

func quoted(vs []string) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = "`" + v + "`"
	}
	return out
}

func text(c protogen.Comments) string {
	return strings.TrimSpace(string(c))
}

// cell makes text safe for one markdown table cell and for Jekyll's Liquid.
func cell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "{{", "{ {")
	return strings.ReplaceAll(s, "{%", "{ %")
}

// hasRealOneof reports a oneof that is not the synthetic one proto3
// "optional" creates.
func hasRealOneof(m *protogen.Message) bool {
	for _, o := range m.Oneofs {
		if !o.Desc.IsSynthetic() {
			return true
		}
	}
	return false
}

// hasNested reports a nested message other than a map entry.
func hasNested(m *protogen.Message) bool {
	for _, n := range m.Messages {
		if !n.Desc.IsMapEntry() {
			return true
		}
	}
	return false
}
