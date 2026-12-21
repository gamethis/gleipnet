// Package style enforces repo-wide file conventions.
package style

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/internal/testutil"
)

// skipDirs are never scanned: VCS data and build or tool output.
var skipDirs = map[string]bool{".git": true, "coverage": true, "dist": true, "bin": true, "node_modules": true}

// block is one piece of YAML: a whole .yaml file, or Markdown front matter
// or a ```yaml fence.
type block struct {
	line    int  // 1-based line of the block in its file: 1, or the opening fence
	partial bool // from Markdown: may be a fragment that does not parse alone
	text    []byte
}

// flowNodes returns "line:col" for every non-empty flow mapping or sequence
// in one YAML stream. Empty [] and {} have no block form and are allowed.
func flowNodes(data []byte) ([]string, error) {
	var out []string
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc yaml.Node
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		walk(&doc, &out)
	}
}

func walk(n *yaml.Node, out *[]string) {
	if n.Style&yaml.FlowStyle != 0 && len(n.Content) > 0 &&
		(n.Kind == yaml.MappingNode || n.Kind == yaml.SequenceNode) {
		*out = append(*out, fmt.Sprintf("%d:%d", n.Line, n.Column))
		return
	}
	for _, c := range n.Content {
		walk(c, out)
	}
}

// yamlBlocks returns the YAML in a Markdown file: its front matter (a leading
// block between --- lines) and the body of every yaml or yml fence,
// de-indented to the fence's own indent. Fences follow CommonMark: ``` or
// ~~~ runs of three or more, an info string whose first word names the
// language in any case, and a close of the same character at least as long.
func yamlBlocks(md []byte) []block {
	var out []block
	text := strings.TrimPrefix(strings.ReplaceAll(string(md), "\r\n", "\n"), "\ufeff")
	lines := strings.Split(text, "\n")
	start := 0
	if len(lines) > 0 && strings.TrimRight(lines[0], " \t") == "---" {
		for j := 1; j < len(lines); j++ {
			if strings.TrimRight(lines[j], " \t") == "---" {
				out = append(out, block{line: 1, partial: true, text: []byte(strings.Join(lines[1:j], "\n") + "\n")})
				start = j + 1
				break
			}
		}
	}
	for i := start; i < len(lines); i++ {
		indent, fence, ok := yamlFence(lines[i])
		if !ok {
			continue
		}
		at := i + 1
		var body []string
		for i++; i < len(lines) && !closes(lines[i], fence); i++ {
			body = append(body, strings.TrimPrefix(lines[i], indent))
		}
		out = append(out, block{line: at, partial: true, text: []byte(strings.Join(body, "\n") + "\n")})
	}
	return out
}

// yamlFence reports whether line opens a yaml or yml fence, and returns its
// leading whitespace and the fence run (``` or ~~~, three or more).
func yamlFence(line string) (indent, fence string, ok bool) {
	rest := strings.TrimLeft(line, " \t")
	indent = line[:len(line)-len(rest)]
	if len(rest) < 3 || (rest[0] != '`' && rest[0] != '~') {
		return "", "", false
	}
	n := len(rest) - len(strings.TrimLeft(rest, rest[:1]))
	if n < 3 {
		return "", "", false
	}
	info := strings.Fields(rest[n:])
	if len(info) == 0 {
		return "", "", false
	}
	lang := strings.ToLower(info[0])
	return indent, rest[:n], lang == "yaml" || lang == "yml"
}

// closes reports whether line closes a fence opened by fence.
func closes(line, fence string) bool {
	t := strings.TrimSpace(line)
	return len(t) >= len(fence) && strings.Trim(t, fence[:1]) == ""
}

// TestYAMLIsBlockStyle fails when any YAML file, any ```yaml block in a
// Markdown file or any Markdown front matter uses flow style ({a: 1} or
// [a, b]) for a non-empty collection (docs/CONTRIBUTING.md, Hard rules).
func TestYAMLIsBlockStyle(t *testing.T) {
	root := testutil.RepoRoot(t)
	n := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".yaml" && ext != ".yml" && ext != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		blocks := []block{{line: 1, text: data}}
		if ext == ".md" {
			blocks = yamlBlocks(data)
		}
		rel, _ := filepath.Rel(root, path)
		for _, b := range blocks {
			n++
			flows, perr := flowNodes(b.text)
			// Doc examples may be fragments; check what parses. A YAML file must parse.
			if perr != nil && !b.partial {
				t.Errorf("%s: not valid YAML: %v", rel, perr)
			}
			for _, at := range flows {
				t.Errorf("%s: YAML from line %d, at %s: flow-style collection; write it in block style", rel, b.line, at)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no YAML found; is the repo root right?")
	}
}

func TestFlowNodes(t *testing.T) {
	cases := map[string]int{
		"a: {b: 1}\n":                    1,
		"a: [1, 2]\n":                    1,
		"- {a: 1}\n":                     1,
		"a: {b: [1]}\n":                  1, // outer only; inner is inside it
		"a: []\nb: {}\n":                 0,
		"a:\n  - 1\n  - b: 2\n":          0,
		"a: |\n  [ x ] && {{.Y}}\n":      0,
		"a: '[not, flow]'\n":             0,
		"---\na: 1\n---\nb: [1]\n":       1,
		"a:\n  b:\n    c: {d: [1, 2]}\n": 1,

		// Top level and nesting.
		"[1, 2]\n":         1,
		"{a: 1}\n":         1,
		"a: [[]]\n":        1, // empty inside non-empty still makes the outer one flow
		"a: [{}]\n":        1,
		"a: [ ]\nb: { }\n": 0, // spaced empties are still empty
		"":                 0,
		"# a: [1]\n":       0,

		// Scalars that merely contain brackets.
		"a: b [c, d]\n":    0,
		"a: \"{x: 1}\"\n":  0,
		"a: >\n  {x: 1}\n": 0,
		"a: |-\n  - [1]\n": 0, // flow inside a block scalar is text

		// Anchors, aliases, merge keys, tags, complex keys.
		"a: &x [1, 2]\nb: *x\n":             1, // reported once, at the anchor
		"a: &x\n  - 1\nb: *x\n":             0,
		"b: &b\n  k: 1\nc:\n  <<: *b\n":     0,
		"b: &b\n  k: 1\nc:\n  <<: {k: 2}\n": 1,
		"a: !!seq [1]\n":                    1,
		"? [a, b]\n: v\n":                   1, // flow in a key

		// Line endings and a byte order mark.
		"a: [1, 2]\r\nb: 2\r\n":        1,
		"a:\r\n  - 1\r\n":              0,
		"a: 1\r\n---\r\nb: {c: 1}\r\n": 1,
		"\ufeffa: [1]\n":               1,

		// Streams.
		"a: 1\n---\n---\nb: [1]\n---\nc: {d: 1}\n": 2,
		"a: 1\n...\n---\nb: [1]\n":                 1,
	}
	for in, want := range cases {
		got, err := flowNodes([]byte(in))
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if len(got) != want {
			t.Errorf("%q: %d flow nodes %v, want %d", in, len(got), got, want)
		}
	}
	if _, err := flowNodes([]byte("a: [\n")); err == nil {
		t.Error("broken YAML not reported")
	}
}

// Positions are what a failure message tells the author to fix, so pin them.
func TestFlowNodePositions(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"a: [1]\n", []string{"1:4"}},
		{"x:\n  - {a: 1}\n", []string{"2:5"}},
		{"---\na: 1\n---\nb: [1]\n", []string{"4:4"}}, // lines run on across documents
		{"a: [1]\nb:\n  c: {d: 1}\n", []string{"1:4", "3:6"}},
		{"a: [1]\r\nb: {c: 1}\r\n", []string{"1:4", "2:4"}},
	}
	for _, c := range cases {
		got, err := flowNodes([]byte(c.in))
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%q: positions %v, want %v", c.in, got, c.want)
		}
	}
}

// A Markdown block that does not parse is skipped, so the flow nodes it holds
// are not reported. flowNodes keeps what parsed before the error and nothing
// after it; the rule relies on that, and these cases show its limit.
func TestFlowNodesOnBrokenYAML(t *testing.T) {
	got, err := flowNodes([]byte("a: [1]\n---\nb: [\n"))
	if err == nil || len(got) != 1 {
		t.Errorf("earlier document: flows %v, err %v; want 1 flow and an error", got, err)
	}
	// GAP: a fragment with one syntax error hides every flow node in it.
	got, err = flowNodes([]byte("a: [1, 2]\n  bad: indent\n"))
	if err == nil || len(got) != 0 {
		t.Errorf("single broken document: flows %v, err %v; want an error and no flows", got, err)
	}
}

func TestYAMLBlocks(t *testing.T) {
	type want struct {
		line int
		text string
	}
	// A case with gap set pins what the code does today although it lets a
	// flow collection through (or reads prose as YAML). Fixing the code means
	// moving the case out of the gap group.
	cases := []struct {
		name string
		md   string
		want []want
		gap  string
	}{
		{"fences and indent",
			"x\n```yaml\na: [1]\n```\n  ```yml\n  b:\n    - 1\n  ```\n```go\nc: [1]\n```\n",
			[]want{{2, "a: [1]\n"}, {5, "b:\n  - 1\n"}}, ""},
		{"front matter", "---\nadrs: [ADR-1]\n---\nbody\n",
			[]want{{1, "adrs: [ADR-1]\n"}}, ""},
		{"front matter not closed", "---\nnot closed\n", nil, ""},
		{"unclosed front matter still finds fences", "---\ntext\n```yaml\na: [1]\n```\n",
			[]want{{3, "a: [1]\n"}}, ""},
		{"front matter then fence", "---\nt: 1\n---\n\n```yaml\na: [1]\n```\n",
			[]want{{1, "t: 1\n"}, {5, "a: [1]\n"}}, ""},
		{"empty front matter", "---\n---\nbody\n", []want{{1, "\n"}}, ""},
		{"yml is a YAML fence too", "```yml\na: 1\n```\n", []want{{1, "a: 1\n"}}, ""},
		{"other languages are not YAML", "```json\n{\"a\": [1]}\n```\n```\na: [1]\n```\n", nil, ""},
		{"no trailing newline", "```yaml\na: 1\n```", []want{{1, "a: 1\n"}}, ""},
		{"closing fence may be indented or trail spaces", "```yaml\na: 1\n  ``` \nz\n", []want{{1, "a: 1\n"}}, ""},
		{"unclosed fence reads to the end", "```yaml\na: 1\nb: [2]\n", []want{{1, "a: 1\nb: [2]\n\n"}}, ""},
		{"two fences in a row", "```yaml\na: 1\n```\n```yaml\nb: 2\n```\n", []want{{1, "a: 1\n"}, {4, "b: 2\n"}}, ""},
		{"empty fence", "```yaml\n```\n", []want{{1, "\n"}}, ""},
		{"CRLF fence", "x\r\n```yaml\r\na: [1]\r\n```\r\n", []want{{2, "a: [1]\n"}}, ""},
		{"CRLF front matter", "---\r\nadrs: [ADR-1]\r\n---\r\nbody\r\n", []want{{1, "adrs: [ADR-1]\n"}}, ""},
		{"list item fence", "- item\n\n  ```yaml\n  a:\n    b: 1\n  ```\n", []want{{3, "a:\n  b: 1\n"}}, ""},
		{"deep indent is removed once", "      ```yaml\n      a:\n        - 1\n      ```\n", []want{{1, "a:\n  - 1\n"}}, ""},
		{"line less indented than its fence is kept", "  ```yaml\n  a:\nb: 1\n  ```\n", []want{{1, "a:\nb: 1\n"}}, ""},
		// An outer fence does not hide the YAML example inside it. This errs
		// towards checking more, never less.
		{"yaml fence inside an outer fence", "````md\n```yaml\na: [1]\n```\n````\n", []want{{2, "a: [1]\n"}}, ""},

		{"uppercase YAML", "```YAML\na: [1]\n```\n", []want{{1, "a: [1]\n"}}, ""},
		{"info string after the language", "```yaml title=x\na: [1]\n```\n", []want{{1, "a: [1]\n"}}, ""},
		{"space before the language", "``` yaml\na: [1]\n```\n", []want{{1, "a: [1]\n"}}, ""},
		{"trailing space after the language", "```yaml \na: [1]\n```\n", []want{{1, "a: [1]\n"}}, ""},
		{"tilde fence", "~~~yaml\na: [1]\n~~~\n", []want{{1, "a: [1]\n"}}, ""},
		{"four backtick fence", "````yaml\na: [1]\n```\nb: 1\n````\n", []want{{1, "a: [1]\n```\nb: 1\n"}}, ""},
		{"backtick fence is not closed by tildes", "```yaml\na: 1\n~~~\n```\n", []want{{1, "a: 1\n~~~\n"}}, ""},
		{"tab indented fence", "-\titem\n\t```yaml\n\ta: [1]\n\t```\n", []want{{2, "a: [1]\n"}}, ""},
		{"front matter after a blank line is not front matter", "\n---\na: [1]\n---\n", nil, ""},
		{"front matter after a BOM", "\ufeff---\na: [1]\n---\n", []want{{1, "a: [1]\n"}}, ""},
		{"front matter delimiter with trailing space", "---  \na: [1]\n---\n", []want{{1, "a: [1]\n"}}, ""},
		{"horizontal rule pair swallows a fence", "---\n\n```yaml\na: [1]\n```\n\n---\n",
			[]want{{1, "\n```yaml\na: [1]\n```\n\n"}},
			"a file that opens with a rule is read as front matter up to the next rule"},
	}
	for _, c := range cases {
		name := c.name
		if c.gap != "" {
			name = "gap/" + name
		}
		t.Run(name, func(t *testing.T) {
			bs := yamlBlocks([]byte(c.md))
			var got []want
			for _, b := range bs {
				if !b.partial {
					t.Errorf("Markdown block %+v must be partial", b)
				}
				got = append(got, want{b.line, string(b.text)})
			}
			if fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("blocks\n got %+v\nwant %+v", got, c.want)
			}
		})
	}
}
