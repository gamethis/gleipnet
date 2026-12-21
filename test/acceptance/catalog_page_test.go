package acceptance

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/internal/testutil"
)

// TestCatalogPage keeps the docs site page in step with catalog.yaml.
// Regenerate with: task docs:acceptance
func TestCatalogPage(t *testing.T) {
	got := renderCatalog(loadCatalog(t))
	path := filepath.Join(repoRoot(), "docs", "acceptance", "catalog.md")
	if *testutil.Update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run task docs:acceptance)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("docs/acceptance/catalog.md is stale; run task docs:acceptance")
	}
}

func cell(s string) string {
	s = strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(s)
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.ReplaceAll(s, "\n", " ")
}

func renderCatalog(c catalog) []byte {
	var b bytes.Buffer
	impl := 0
	for _, k := range c.Cases {
		if k.Status == "implemented" {
			impl++
		}
	}
	fmt.Fprintf(&b, "---\ntitle: Acceptance catalog\n---\n\n")
	fmt.Fprintf(&b, "<!-- Generated from test/acceptance/catalog.yaml. Do not edit; run task docs:acceptance. -->\n\n")
	fmt.Fprintf(&b, "# Acceptance catalog\n\n")
	fmt.Fprintf(&b, "Every acceptance case, what it proves, and its status. Current phase: **%d**. ", c.CurrentPhase)
	fmt.Fprintf(&b, "%d cases: %d implemented, %d planned. See [how acceptance tests work](./index.md).\n\n", len(c.Cases), impl, len(c.Cases)-impl)

	// Group by area (ACC-<AREA>-NNN), in catalog order.
	areas := map[string]string{
		"VAL": "Validator", "CFG": "Config items", "PUB": "Publisher", "EXE": "Executor",
		"ORD": "Apply order", "POL": "Poller", "TST": "Tester", "TRN": "Transports and platforms", "VER": "Vendor version matrix", "SRV": "Server settings, storage, metrics and logging",
	}
	var order []string
	byArea := map[string][]acase{}
	for _, k := range c.Cases {
		a := strings.Split(k.ID, "-")[1]
		if _, ok := byArea[a]; !ok {
			order = append(order, a)
		}
		byArea[a] = append(byArea[a], k)
	}
	for _, a := range order {
		name := areas[a]
		if name == "" {
			name = a
		}
		fmt.Fprintf(&b, "## %s\n\n", name)
		for _, k := range byArea[a] {
			fmt.Fprintf(&b, "### %s: %s\n\n", k.ID, cell(k.Title))
			fmt.Fprintf(&b, "Phase %d · level `%s` · **%s**", k.Phase, k.Level, k.Status)
			if k.Status == "implemented" {
				fmt.Fprintf(&b, " · `Test%s`", strings.ReplaceAll(k.ID, "-", ""))
			}
			b.WriteString("\n\n")
			for _, row := range [][2]string{{"Given", k.Given}, {"When", k.When}, {"Then", k.Then}, {"Notes", k.Notes}} {
				if row[1] != "" {
					fmt.Fprintf(&b, "- **%s:** %s\n", row[0], cell(row[1]))
				}
			}
			if len(k.Features) > 0 {
				fmt.Fprintf(&b, "- **Features:** `%s`\n", strings.Join(k.Features, "`, `"))
			}
			if len(k.Types) > 0 {
				ts := append([]string(nil), k.Types...)
				sort.Strings(ts)
				fmt.Fprintf(&b, "- **Config objects:** %s\n", strings.Join(ts, ", "))
			}
			b.WriteString("\n")
		}
	}

	// Feature index: which cases prove each feature.
	b.WriteString("## Feature index\n\n| Feature | Cases |\n| --- | --- |\n")
	for _, f := range c.Features {
		var ids []string
		for _, k := range c.Cases {
			for _, kf := range k.Features {
				if kf == f {
					ids = append(ids, k.ID)
				}
			}
		}
		fmt.Fprintf(&b, "| `%s` | %s |\n", f, strings.Join(ids, ", "))
	}
	return b.Bytes()
}
