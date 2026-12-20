package docs

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLinkChecker proves TestLinks catches broken links: it runs the checker
// over a scratch page with good and bad links.
func TestLinkChecker(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("other.md", "# Other page\n\n## Rule CV1001: name *must* be set\n\n## Dup\n\n## Dup\n\n### Custom {#my-id}\n\n<a id=\"html-anchor\"></a>\n")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	page := write("page.md", "---\ntitle: [x](front-matter-is-skipped.md)\n---\n"+
		"# Page title\n\n"+
		"[ok](other.md) [ok](other.md#other-page) [ok](other.md#rule-cv1001-name-must-be-set)\n"+
		"[ok](other.md#dup) [ok](other.md#dup-1) [ok](other.md#my-id) [ok](other.md#html-anchor)\n"+
		"[ok](#page-title) [ok](sub/) ![img](other.md \"title\") [web](https://example.com/x#y)\n"+
		"`[code](missing-in-code-span.md)`\n"+
		"```\n[code](missing-in-fence.md)\n```\n"+
		"[bad](missing.md)\n"+
		"[bad](other.md#nope)\n"+
		"[bad](#nope)\n"+
		"[bad](/abs.md)\n"+
		"[ref]: missing-ref.md\n")

	links, err := pageLinks(page)
	if err != nil {
		t.Fatal(err)
	}
	anchorsOf := func(p string) map[string]bool {
		a, err := headingAnchors(p)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	var bad []string
	for _, l := range links {
		if msg := checkLink(page, l.target, anchorsOf); msg != "" {
			bad = append(bad, l.target)
		}
	}
	want := []string{"missing.md", "other.md#nope", "#nope", "/abs.md", "missing-ref.md"}
	if len(bad) != len(want) {
		t.Fatalf("broken links = %q, want %q", bad, want)
	}
	for i := range want {
		if bad[i] != want[i] {
			t.Fatalf("broken links = %q, want %q", bad, want)
		}
	}
	if n := len(links); n != 16 {
		t.Errorf("found %d links, want 16", n)
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Hello World":                       "hello-world",
		"Rule CV1001: name *must* be set":   "rule-cv1001-name-must-be-set",
		"[ADR-0014](adr/0014.md) docs site": "adr-0014-docs-site",
		"<code>gleip</code> validate":       "gleip-validate",
		"snake_case and kebab-case":         "snake_case-and-kebab-case",
	} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
