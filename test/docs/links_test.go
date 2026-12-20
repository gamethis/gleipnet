package docs

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	defer func() {
		t.Logf("checked %d links in %d pages", checked, len(pages))
		if checked == 0 {
			t.Error("no links found: the link scanner is broken")
		}
	}()
	for _, page := range pages {
		links, err := pageLinks(page)
		if err != nil {
			t.Errorf("%s: %v", rel(page), err)
			continue
		}
		checked += len(links)
		for _, l := range links {
			if msg := checkLink(page, l.target, anchorsOf); msg != "" {
				t.Errorf("%s:%d: link %q: %s", rel(page), l.line, l.target, msg)
			}
		}
	}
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
}

var (
	// inlineLinkRe matches [text](target) and ![alt](target), with an
	// optional "title" after the target.
	inlineLinkRe = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]*)>?(?:\s+"[^"]*")?\s*\)`)
	// refDefRe matches a reference definition: [label]: target
	refDefRe = regexp.MustCompile(`^\s{0,3}\[[^\]]+\]:\s*<?([^\s>]+)>?`)
	codeSpan = regexp.MustCompile("`+[^`]*`+")
	fenceRe  = regexp.MustCompile("^\\s{0,3}(```+|~~~+)")
)

// pageLinks returns the link targets of a Markdown page, outside fenced code
// blocks and code spans.
func pageLinks(p string) ([]link, error) {
	var out []link
	err := scanProse(p, func(n int, line string) {
		if m := refDefRe.FindStringSubmatch(line); m != nil {
			out = append(out, link{n, m[1]})
			return
		}
		line = codeSpan.ReplaceAllString(line, "")
		for _, m := range inlineLinkRe.FindAllStringSubmatch(line, -1) {
			out = append(out, link{n, m[1]})
		}
	})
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
		if id := explicitIDRe.FindStringSubmatch(text); id != nil {
			out[id[1]] = true
			text = explicitIDRe.ReplaceAllString(text, "")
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
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func rel(p string) string {
	r, err := filepath.Rel(root(), p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(r)
}
