package docs

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// TestLinks checks every relative link in every Markdown file of the repo
// (ADR-0014): the target file or folder must exist, and a #fragment must
// name a heading of the target page. Web links (http, https, mailto) are not
// fetched: the test runs offline.
func TestLinks(t *testing.T) {
	pages, err := markdownFiles(root())
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) == 0 {
		t.Fatal("no Markdown files found")
	}
	anchors := map[string]map[string]bool{}
	anchorsOf := func(p string) map[string]bool {
		if a, ok := anchors[p]; ok {
			return a
		}
		a, err := headingAnchors(p)
		if err != nil {
			t.Errorf("%s: %v", rel(p), err)
		}
		anchors[p] = a
		return a
	}
	checked := 0
	for _, page := range pages {
		links, err := pageLinks(page)
		if err != nil {
			t.Errorf("%s: %v", rel(page), err)
			continue
		}
		checked += len(links)
		for _, l := range links {
			if msg := l.problem(page, anchorsOf); msg != "" {
				t.Errorf("%s:%d: link %q: %s", rel(page), l.line, l.target, msg)
			}
		}
	}
	t.Logf("checked %d links in %d pages", checked, len(pages))
	if checked == 0 {
		t.Error("no links found: the link scanner is broken")
	}
}

// problem returns why l, written in page, is broken, or "".
func (l link) problem(page string, anchorsOf func(string) map[string]bool) string {
	if l.err != "" {
		return l.err
	}
	return checkLink(page, l.target, anchorsOf)
}

// checkLink returns why target, written in page, is broken, or "".
func checkLink(page, target string, anchorsOf func(string) map[string]bool) string {
	if target == "" {
		return "empty target"
	}
	u, err := url.Parse(target)
	if err != nil {
		return err.Error()
	}
	if u.Scheme != "" || u.Host != "" {
		return "" // web link: not checked offline
	}
	if strings.HasPrefix(u.Path, "/") {
		return "absolute path: use a path relative to the page"
	}
	dest := page
	if u.Path != "" {
		dest = filepath.Join(filepath.Dir(page), filepath.FromSlash(u.Path))
		if _, err := os.Stat(dest); err != nil {
			return "no such file or folder"
		}
		if inDir(page, siteRoot()) && !inDir(dest, siteRoot()) {
			return "page is on the docs site (source docs/), target is outside docs/ and is not published"
		}
	}
	if u.Fragment == "" {
		return ""
	}
	if !strings.EqualFold(filepath.Ext(dest), ".md") {
		return "" // anchors are checked only in Markdown pages
	}
	if !anchorsOf(dest)[u.Fragment] {
		return fmt.Sprintf("no heading with anchor #%s in %s", u.Fragment, rel(dest))
	}
	return ""
}

// markdownFiles lists every .md file under dir, skipping hidden folders such
// as .git and .claude and anything under testdata.
func markdownFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if p != dir && (strings.HasPrefix(name, ".") || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(p), ".md") {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

type link struct {
	line   int
	target string
	err    string // set when the link is broken without needing a file check
}

var (
	// inlineLinkRe matches the "](target)" part of [text](target) and
	// ![alt](target), so nested brackets in the text, such as a badge image
	// inside a link, cannot hide the outer target. The target is <angle
	// bracketed> (spaces allowed, group 1) or bare with balanced parentheses
	// (group 2); an optional "title" may follow.
	inlineLinkRe = regexp.MustCompile(`\]\(\s*(?:<([^>]*)>|((?:[^()\s]|\([^()\s]*\))*))(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`)
	// refUseRe matches [text][label] and the collapsed form [label][].
	refUseRe = regexp.MustCompile(`\[([^\]]+)\]\[([^\]]*)\]`)
	// refDefRe matches a reference definition: [label]: target
	refDefRe = regexp.MustCompile(`^\s{0,3}\[([^\]]+)\]:\s*(?:<([^>]*)>|(\S+))`)
	// htmlAttrRe finds the first href or src attribute of an inline HTML tag,
	// such as the logo and badges in README.md. Tags that span lines are not
	// seen.
	htmlAttrRe = regexp.MustCompile(`(?i)<[a-z][^>]*?\s(?:href|src)=(?:"([^"]*)"|'([^']*)')[^>]*>`)
	codeSpan   = regexp.MustCompile("`+[^`]*`+")
	fenceRe    = regexp.MustCompile("^\\s{0,3}(```+|~~~+)")
)

// refKey normalises a reference label the CommonMark way: case-folded, runs
// of white space collapsed.
func refKey(label string) string {
	return strings.ToLower(strings.Join(strings.Fields(label), " "))
}

// pageLinks returns the link targets of a Markdown page, outside fenced code
// blocks and code spans: inline links and images, reference definitions, and
// href and src attributes of inline HTML. A [text][label] with no definition
// is returned as a broken link. Footnotes ([^1] and [^1]: body) are not
// links; links in a footnote's body are.
func pageLinks(p string) ([]link, error) {
	var out []link
	defs := map[string]bool{}
	type use struct {
		line  int
		label string
		text  string
	}
	var uses []use
	err := scanProse(p, func(n int, line string) {
		if m := refDefRe.FindStringSubmatch(line); m != nil && !strings.HasPrefix(m[1], "^") {
			defs[refKey(m[1])] = true
			t := m[2]
			if t == "" {
				t = m[3]
			}
			out = append(out, link{line: n, target: t})
			return
		}
		line = codeSpan.ReplaceAllString(line, "")
		for _, m := range inlineLinkRe.FindAllStringSubmatch(line, -1) {
			t := m[1]
			if t == "" {
				t = m[2]
			}
			out = append(out, link{line: n, target: t})
		}
		for _, m := range refUseRe.FindAllStringSubmatch(line, -1) {
			if strings.HasPrefix(m[1], "^") || strings.HasPrefix(m[2], "^") {
				continue // footnote reference, such as [^1][^2] or [aside][^1]
			}
			label := m[2]
			if label == "" {
				label = m[1]
			}
			uses = append(uses, use{n, label, m[0]})
		}
		for _, m := range htmlAttrRe.FindAllStringSubmatch(line, -1) {
			t := m[1]
			if t == "" {
				t = m[2]
			}
			out = append(out, link{line: n, target: t})
		}
	})
	for _, u := range uses {
		if !defs[refKey(u.label)] {
			out = append(out, link{line: u.line, target: u.text, err: "reference label " + strconv.Quote(u.label) + " is not defined"})
		}
	}
	return out, err
}

// scanProse calls fn for each line of p that is outside a fenced code block
// and outside front matter.
func scanProse(p string, fn func(n int, line string)) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var fence string
	frontMatter := false
	for n := 1; s.Scan(); n++ {
		line := strings.TrimRight(s.Text(), "\r")
		if n == 1 && line == "---" {
			frontMatter = true
			continue
		}
		if frontMatter {
			if line == "---" {
				frontMatter = false
			}
			continue
		}
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			mark := m[1]
			switch {
			case fence == "":
				fence = mark
			case mark[0] == fence[0] && len(mark) >= len(fence):
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		fn(n, line)
	}
	return s.Err()
}

var (
	headingRe = regexp.MustCompile(`^\s{0,3}#{1,6}\s+(.*?)\s*#*\s*$`)
	// explicitIDRe matches a kramdown attribute list such as {#my-id}.
	explicitIDRe = regexp.MustCompile(`\{:?\s*#([A-Za-z0-9_-]+)\s*\}`)
	htmlIDRe     = regexp.MustCompile(`<a\s+(?:name|id)="([^"]+)"`)
)

// headingAnchors returns the anchors a Markdown page defines: one per
// heading, as GitHub and kramdown's GFM parser derive them, plus explicit
// {#id} and <a id="..."> anchors.
func headingAnchors(p string) (map[string]bool, error) {
	out := map[string]bool{}
	seen := map[string]int{}
	err := scanProse(p, func(_ int, line string) {
		for _, m := range htmlIDRe.FindAllStringSubmatch(line, -1) {
			out[m[1]] = true
		}
		m := headingRe.FindStringSubmatch(line)
		if m == nil {
			return
		}
		text := m[1]
		// kramdown (the site) uses an explicit {#id}; GitHub ignores it and
		// slugs the whole text, braces dropped. Both anchors are valid.
		if id := explicitIDRe.FindStringSubmatch(text); id != nil {
			out[id[1]] = true
		}
		slug := slugify(text)
		if k := seen[slug]; k > 0 {
			out[fmt.Sprintf("%s-%d", slug, k)] = true
		} else {
			out[slug] = true
		}
		seen[slug]++
	})
	return out, err
}

var (
	mdLinkTextRe = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	htmlTagRe    = regexp.MustCompile(`<[^>]+>`)
)

// slugify derives a heading's anchor the way GitHub does: link markup and
// HTML tags dropped, lower case, punctuation other than - and _ removed,
// spaces turned into hyphens.
func slugify(heading string) string {
	s := mdLinkTextRe.ReplaceAllString(heading, "$1")
	s = htmlTagRe.ReplaceAllString(s, "")
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// siteRoot is the Jekyll source folder (.github/workflows/pages.yml): only
// files under it are published.
func siteRoot() string { return filepath.Join(root(), "docs") }

// inDir reports whether path p is dir or lies under it.
func inDir(p, dir string) bool {
	r, err := filepath.Rel(dir, p)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func rel(p string) string {
	r, err := filepath.Rel(root(), p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(r)
}
