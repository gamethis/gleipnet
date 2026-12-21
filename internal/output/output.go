// Package output renders validation reports as a table, JSON, YAML or SARIF.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/validate"
)

// Formats accepted by Render.
var Formats = []string{"table", "json", "yaml", "sarif"}

// Render writes r to w in format.
func Render(w io.Writer, r *validate.Report, format string) error {
	switch format {
	case "table":
		return table(w, r)
	case "json":
		return JSON(w, r)
	case "yaml":
		b, err := yaml.Marshal(toGeneric(r))
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	case "sarif":
		return JSON(w, sarif(r))
	default:
		return fmt.Errorf("unknown output format %q (use %s)", format, strings.Join(Formats, ", "))
	}
}

// JSON writes v as indented JSON with a trailing newline.
func JSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// toGeneric round-trips through JSON so YAML uses the JSON field names.
func toGeneric(v any) any {
	b, _ := json.Marshal(v)
	var g any
	_ = json.Unmarshal(b, &g)
	return g
}

func table(w io.Writer, r *validate.Report) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "DEVICE\tREGION\tPLATFORM\tMODEL\tPROFILE\tERRORS\tWARNINGS")
	for _, d := range r.Devices {
		profile := d.ModelProfile
		switch {
		case profile == "":
			profile = "-"
		case !d.ProfileVerified:
			profile += " (unverified)"
		}
		scope := ""
		if !d.InScope {
			scope = " (other region)"
		}
		fmt.Fprintf(tw, "%s%s\t%s\t%s\t%s\t%s\t%d\t%d\n", d.Device, scope, d.Region, d.Platform, d.Model, profile, d.Errors, d.Warnings)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(r.Issues) > 0 {
		fmt.Fprintln(w)
		tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "SEVERITY\tCODE\tDEVICE\tPATH\tMESSAGE")
		for _, is := range r.Issues {
			dev := is.Device
			if dev == "" {
				dev = "-"
			}
			path := is.Path
			if is.Line > 0 {
				path = fmt.Sprintf("%s (line %d)", path, is.Line)
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", is.Severity, is.Code, dev, path, is.Message)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	verdict := "VALID"
	if !r.Valid {
		verdict = "INVALID"
	}
	_, err := fmt.Fprintf(w, "\n%s: %d device(s), %d error(s), %d warning(s)\n", verdict, len(r.Devices), r.Errors, r.Warnings)
	return err
}

// sarif converts a report to SARIF 2.1.0 for code-scanning tools.
func sarif(r *validate.Report) map[string]any {
	ruleIdx := map[string]int{}
	var rules []any
	infos := validate.Rules()
	sort.Slice(infos, func(i, j int) bool { return infos[i].Code < infos[j].Code })
	for _, ri := range infos {
		ruleIdx[ri.Code] = len(rules)
		rules = append(rules, map[string]any{
			"id":               ri.Code,
			"shortDescription": map[string]any{"text": ri.Summary},
		})
	}
	results := []any{}
	for _, is := range r.Issues {
		level := "error"
		if is.Severity == validate.SeverityWarning {
			level = "warning"
		}
		res := map[string]any{
			"ruleId":  is.Code,
			"level":   level,
			"message": map[string]any{"text": is.Message},
			"locations": []any{map[string]any{
				"logicalLocations": []any{map[string]any{"fullyQualifiedName": is.Path, "kind": "member"}},
			}},
		}
		if i, ok := ruleIdx[is.Code]; ok {
			res["ruleIndex"] = i
		}
		if is.Line > 0 {
			res["locations"] = []any{map[string]any{
				"physicalLocation": map[string]any{"region": map[string]any{"startLine": is.Line, "startColumn": max(is.Column, 1)}},
				"logicalLocations": []any{map[string]any{"fullyQualifiedName": is.Path, "kind": "member"}},
			}}
		}
		results = append(results, res)
	}
	return map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []any{map[string]any{
			"tool": map[string]any{"driver": map[string]any{
				"name": "gleipnet-validate", "version": r.ValidatorVersion, "rules": rules,
			}},
			"results": results,
		}},
	}
}
