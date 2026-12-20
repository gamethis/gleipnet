package docs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// scratch writes files, keyed by slash path, into a new temporary folder and
// returns the folder.
func scratch(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// brokenLinks returns every link TestLinks finds on page and, in page order,
// the targets it reports broken.
func brokenLinks(t *testing.T, page string) (links []link, bad []string) {
	t.Helper()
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
	for _, l := range links {
		if l.problem(page, anchorsOf) != "" {
			bad = append(bad, l.target)
		}
	}
	return links, bad
}

// TestLinkChecker proves TestLinks catches broken links: it runs the checker
// over a scratch page with good and bad links.
func TestLinkChecker(t *testing.T) {
	dir := scratch(t, map[string]string{
		"other.md":  "# Other page\n\n## Rule CV1001: name *must* be set\n\n## Dup\n\n## Dup\n\n### Custom {#my-id}\n\n<a id=\"html-anchor\"></a>\n",
		"sub/x.txt": "",
		"page.md": "---\ntitle: [x](front-matter-is-skipped.md)\n---\n" +
			"# Page title\n\n" +
			"[ok](other.md) [ok](other.md#other-page) [ok](other.md#rule-cv1001-name-must-be-set)\n" +
			"[ok](other.md#dup) [ok](other.md#dup-1) [ok](other.md#my-id) [ok](other.md#custom-my-id) [ok](other.md#html-anchor)\n" +
			"[ok](#page-title) [ok](sub/) ![img](other.md \"title\") [web](https://example.com/x#y)\n" +
			"`[code](missing-in-code-span.md)`\n" +
			"```\n[code](missing-in-fence.md)\n```\n" +
			"[bad](missing.md)\n" +
			"[bad](other.md#nope)\n" +
			"[bad](#nope)\n" +
			"[bad](/abs.md)\n" +
			"[ref]: missing-ref.md\n",
	})
	links, bad := brokenLinks(t, filepath.Join(dir, "page.md"))
	want := []string{"missing.md", "other.md#nope", "#nope", "/abs.md", "missing-ref.md"}
	if !slices.Equal(bad, want) {
		t.Errorf("broken links = %q, want %q", bad, want)
	}
	if n := len(links); n != 17 {
		t.Errorf("found %d links, want 17", n)
	}
}

// TestLinkCheckerForms covers link syntax a naive scanner skips silently:
// nested brackets, angle-bracket and parenthesised targets, percent-encoding,
// reference links, footnotes and inline HTML. A skipped link is a false pass.
func TestLinkCheckerForms(t *testing.T) {
	dir := scratch(t, map[string]string{
		"other.md":      "# Other page\n",
		"with space.md": "# Spaced\n",
		"paren_(x).md":  "# Paren\n",
		"page.md": "" +
			"[![badge](other.md)](other.md#other-page)\n" +
			"[ok](<other.md>) [ok](<with space.md>) [ok](with%20space.md) [ok](paren_(x).md)\n" +
			"[ok](other.md 'single quoted title') [ok][Lbl] [Coll][] <a href=\"other.md\"><img src='other.md'></a>\n" +
			"[lbl]: other.md\n" +
			"[coll]: <with space.md>\n" +
			"<!-- shields -->\n" +
			"Two footnotes[^1][^2] and [an aside][^1] are not links.\n" +
			"[^1]: A footnote body is not a link target.\n" +
			"[^2]: But a link in it is: [bad](missing-in-footnote.md)\n" +
			"[![badge](other.md)](missing-outer.md)\n" +
			"[bad](<no such.md>) [bad](with%20nope.md) [bad](paren_(y).md)\n" +
			"[bad](other.md#Other-Page) [bad][undef] [Undef2][]\n" +
			"<img src=\"missing-img.png\" alt=\"x\"> <a href='missing-a.md'>x</a>\n",
	})
	links, bad := brokenLinks(t, filepath.Join(dir, "page.md"))
	want := []string{"missing-in-footnote.md", "missing-outer.md", "no such.md", "with%20nope.md", "paren_(y).md",
		"other.md#Other-Page", "missing-img.png", "missing-a.md", "[bad][undef]", "[Undef2][]"}
	if !slices.Equal(bad, want) {
		t.Errorf("broken links = %q, want %q", bad, want)
	}
	// Every link above is seen: a skipped one is a false pass.
	if n := len(links); n != 22 {
		t.Errorf("found %d links, want 22", n)
	}
}

// TestUndefinedLabelMessage checks that TestLinks reports an undefined
// reference label as such, not as a missing file.
func TestUndefinedLabelMessage(t *testing.T) {
	dir := scratch(t, map[string]string{"page.md": "[text][nope]\n"})
	page := filepath.Join(dir, "page.md")
	links, err := pageLinks(page)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("found %d links, want 1", len(links))
	}
	if got, want := links[0].problem(page, nil), `reference label "nope" is not defined`; got != want {
		t.Errorf("problem = %q, want %q", got, want)
	}
}

// TestSiteBoundary covers the docs-site rule: only docs/ is published
// (.github/workflows/pages.yml), so a page under docs/ may not link outside it.
func TestSiteBoundary(t *testing.T) {
	none := func(string) map[string]bool { return nil }
	docsPage := filepath.Join(siteRoot(), "index.md")
	if msg := checkLink(docsPage, "../README.md", none); !strings.Contains(msg, "outside docs/") {
		t.Errorf("docs/index.md -> ../README.md: %q, want an outside-docs error", msg)
	}
	if msg := checkLink(docsPage, "adr/README.md", none); msg != "" {
		t.Errorf("docs/index.md -> adr/README.md: %q, want ok", msg)
	}
	if msg := checkLink(filepath.Join(root(), "README.md"), "docs/index.md", none); msg != "" {
		t.Errorf("README.md -> docs/index.md: %q, want ok", msg)
	}
	dir := filepath.Join(root(), "docs")
	for p, want := range map[string]bool{
		"docs":              true,
		"docs/a/b.md":       true,
		"docsx/a.md":        false,
		"README.md":         false,
		"docs/../README.md": false,
	} {
		if got := inDir(filepath.Join(root(), filepath.FromSlash(p)), dir); got != want {
			t.Errorf("inDir(%s, docs) = %v, want %v", p, got, want)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Hello World":                       "hello-world",
		"Rule CV1001: name *must* be set":   "rule-cv1001-name-must-be-set",
		"[ADR-0014](adr/0014.md) docs site": "adr-0014-docs-site",
		"<code>gleip</code> validate":       "gleip-validate",
		"snake_case and kebab-case":         "snake_case-and-kebab-case",
		"Café déjà vu":                      "café-déjà-vu",
		"Cafe\u0301 decomposed":             "cafe\u0301-decomposed",
		"\U0001F680 Launch":                 "-launch",
	} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
