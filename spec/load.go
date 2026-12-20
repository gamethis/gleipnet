package spec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Schema-layer issue codes reported by Parse.
const (
	CodeSyntax       = "CV1001" // YAML/JSON syntax error
	CodeUnknownField = "CV1002" // key not in the schema
	CodeType         = "CV1003" // wrong value type
	CodeEnum         = "CV1004" // value not in allowed set
	CodeRequired     = "CV1005" // required field missing
	CodeHeader       = "CV1006" // apiVersion or kind not supported
	CodeDuplicateKey = "CV1007" // same key twice in one mapping
)

// FieldError is one schema problem with its location.
type FieldError struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Message string `json:"message"`
}

// Error implements error.
func (e FieldError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s %s (line %d): %s", e.Code, e.Path, e.Line, e.Message)
	}
	return fmt.Sprintf("%s %s: %s", e.Code, e.Path, e.Message)
}

// LoadError is returned by Load when the document has schema problems.
type LoadError struct {
	Errors []FieldError
}

// Error implements error.
func (e *LoadError) Error() string {
	parts := make([]string, len(e.Errors))
	for i, fe := range e.Errors {
		parts[i] = fe.Error()
	}
	return strings.Join(parts, "; ")
}

// MaxDocumentBytes caps the size of a document Parse accepts.
const MaxDocumentBytes = 32 << 20

// Load reads a YAML or JSON ConfigSet and returns it, or a *LoadError listing
// every schema problem found.
func Load(r io.Reader) (*ConfigSet, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxDocumentBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cs, errs := Parse(b)
	if len(errs) > 0 {
		return nil, &LoadError{Errors: errs}
	}
	return cs, nil
}

// Parse checks a YAML or JSON document against the schema and decodes it.
// When any FieldError is returned the ConfigSet is nil.
func Parse(b []byte) (*ConfigSet, []FieldError) {
	if len(b) > MaxDocumentBytes {
		return nil, []FieldError{docErr(CodeSyntax, fmt.Sprintf("document larger than %d bytes", MaxDocumentBytes))}
	}
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(b))
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, []FieldError{docErr(CodeSyntax, "empty document")}
		}
		return nil, []FieldError{syntaxErr(err)}
	}
	root := doc.Content[0]
	w := &walker{}
	w.walk(root, reflect.TypeOf(ConfigSet{}), "", "")
	if len(w.errs) == 0 {
		w.checkHeader(root)
	}
	if len(w.errs) > 0 {
		return nil, w.errs
	}
	var generic any
	if err := root.Decode(&generic); err != nil {
		return nil, []FieldError{docErr(CodeSyntax, err.Error())}
	}
	js, err := json.Marshal(normalize(generic))
	if err != nil {
		return nil, []FieldError{docErr(CodeSyntax, err.Error())}
	}
	var cs ConfigSet
	if err := json.Unmarshal(js, &cs); err != nil {
		return nil, []FieldError{docErr(CodeType, err.Error())}
	}
	return &cs, nil
}

// normalize converts YAML-decoded values into JSON-encodable ones.
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, e := range t {
			t[k] = normalize(e)
		}
		return t
	case map[any]any:
		m := make(map[string]any, len(t))
		for k, e := range t {
			m[fmt.Sprint(k)] = normalize(e)
		}
		return m
	case []any:
		for i, e := range t {
			t[i] = normalize(e)
		}
		return t
	default:
		return v
	}
}

type walker struct {
	errs []FieldError
}

func (w *walker) add(code string, n *yaml.Node, path, format string, args ...any) {
	fe := FieldError{Code: code, Path: path, Message: fmt.Sprintf(format, args...)}
	if n != nil {
		fe.Line, fe.Column = n.Line, n.Column
	}
	if fe.Path == "" {
		fe.Path = "$"
	}
	w.errs = append(w.errs, fe)
}

func (w *walker) checkHeader(root *yaml.Node) {
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		switch k.Value {
		case "apiVersion":
			if v.Value != APIVersion {
				w.add(CodeHeader, v, "apiVersion", "unsupported apiVersion %q, want %q", v.Value, APIVersion)
			}
		case "kind":
			if v.Value != KindConfigSet {
				w.add(CodeHeader, v, "kind", "unsupported kind %q, want %q", v.Value, KindConfigSet)
			}
		}
	}
}

var managedIface = reflect.TypeOf((*interface{ managedMarker() })(nil)).Elem()

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func (w *walker) walk(n *yaml.Node, t reflect.Type, path, enum string) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if isNull(n) {
		return // null means "unset" for every field
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch {
	case t.Kind() == reflect.Interface:
		return // free-form value (native payloads, OSPF area ids)
	case t.Kind() == reflect.Struct && t.Implements(managedIface):
		if n.Kind == yaml.SequenceNode {
			itemField, _ := t.FieldByName("Items")
			w.walkSeq(n, itemField.Type.Elem(), path, "")
			return
		}
		w.walkStruct(n, t, path)
	case t.Kind() == reflect.Struct:
		w.walkStruct(n, t, path)
	case t.Kind() == reflect.Slice:
		if n.Kind != yaml.SequenceNode {
			w.add(CodeType, n, path, "expected a list")
			return
		}
		w.walkSeq(n, t.Elem(), path, enum)
	case t.Kind() == reflect.Map:
		if n.Kind != yaml.MappingNode {
			w.add(CodeType, n, path, "expected a mapping")
			return
		}
		seen := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if seen[k.Value] {
				w.add(CodeDuplicateKey, k, join(path, k.Value), "duplicate key %q", k.Value)
				continue
			}
			seen[k.Value] = true
			w.walk(n.Content[i+1], t.Elem(), join(path, k.Value), "")
		}
	default:
		w.walkScalar(n, t, path, enum)
	}
}

func (w *walker) walkSeq(n *yaml.Node, elem reflect.Type, path, enum string) {
	for i, c := range n.Content {
		w.walk(c, elem, fmt.Sprintf("%s[%d]", path, i), enum)
	}
}

func (w *walker) walkStruct(n *yaml.Node, t reflect.Type, path string) {
	if n.Kind != yaml.MappingNode {
		w.add(CodeType, n, path, "expected a mapping")
		return
	}
	fields := FieldsOf(t)
	byName := make(map[string]FieldInfo, len(fields))
	for _, f := range fields {
		byName[f.Name] = f
	}
	present := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if present[k.Value] {
			w.add(CodeDuplicateKey, k, join(path, k.Value), "duplicate key %q", k.Value)
			continue
		}
		f, ok := byName[k.Value]
		if !ok {
			w.add(CodeUnknownField, k, join(path, k.Value), "unknown field %q%s", k.Value, suggest(k.Value, fields))
			continue
		}
		present[k.Value] = !isNull(v) && (v.Kind != yaml.ScalarNode || v.Value != "" || v.Tag != "!!str")
		w.walk(v, f.Type, join(path, k.Value), f.Enum)
	}
	for _, f := range fields {
		if f.Required && !present[f.Name] {
			w.add(CodeRequired, n, join(path, f.Name), "required field %q is missing", f.Name)
		}
	}
}

func (w *walker) walkScalar(n *yaml.Node, t reflect.Type, path, enum string) {
	if n.Kind != yaml.ScalarNode {
		w.add(CodeType, n, path, "expected a %s value", kindName(t))
		return
	}
	ok := false
	switch t.Kind() {
	case reflect.String:
		ok = n.Tag == "!!str" || n.Tag == "!!timestamp"
		if !ok {
			w.add(CodeType, n, path, "expected a string, got %s; quote the value", strings.TrimPrefix(n.Tag, "!!"))
			return
		}
	case reflect.Bool:
		ok = n.Tag == "!!bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		ok = n.Tag == "!!int"
		if ok {
			if _, err := strconv.ParseInt(n.Value, 0, 64); err != nil {
				ok = false
			}
		}
	case reflect.Float32, reflect.Float64:
		ok = n.Tag == "!!int" || n.Tag == "!!float"
	}
	if !ok {
		w.add(CodeType, n, path, "expected a %s, got %q", kindName(t), n.Value)
		return
	}
	if enum != "" && !inEnum(n.Value, enum) {
		w.add(CodeEnum, n, path, "value %q not allowed; use one of: %s", n.Value, strings.ReplaceAll(enum, "|", ", "))
	}
}

func inEnum(v, enum string) bool {
	for _, e := range strings.Split(enum, "|") {
		if e == v {
			return true
		}
	}
	return false
}

func kindName(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Float32, reflect.Float64:
		return "number"
	default:
		return "integer"
	}
}

// suggest returns a "did you mean" hint for a misspelled key.
func suggest(key string, fields []FieldInfo) string {
	best, bestD := "", 3
	for _, f := range fields {
		if d := distance(key, f.Name); d < bestD {
			best, bestD = f.Name, d
		}
	}
	if best == "" {
		return ""
	}
	return fmt.Sprintf("; did you mean %q?", best)
}

// distance is the Levenshtein edit distance.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// FieldInfo describes one schema field, read from struct tags.
type FieldInfo struct {
	Name     string
	GoName   string
	Index    int
	Type     reflect.Type
	Required bool
	Enum     string
	Format   string
	Key      bool
	Secret   bool
}

// FieldsOf lists the schema fields of a struct type in declaration order.
func FieldsOf(t reflect.Type) []FieldInfo {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	out := make([]FieldInfo, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(sf.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		out = append(out, FieldInfo{
			Name:     name,
			GoName:   sf.Name,
			Index:    i,
			Type:     sf.Type,
			Required: sf.Tag.Get("req") == "true",
			Enum:     sf.Tag.Get("enum"),
			Format:   sf.Tag.Get("fmt"),
			Key:      sf.Tag.Get("key") == "true",
			Secret:   sf.Tag.Get("secret") == "true",
		})
	}
	return out
}

// SortFieldErrors orders errors by line, then path, for stable output.
func SortFieldErrors(errs []FieldError) {
	sort.SliceStable(errs, func(i, j int) bool {
		if errs[i].Line != errs[j].Line {
			return errs[i].Line < errs[j].Line
		}
		return errs[i].Path < errs[j].Path
	})
}

func docErr(code, msg string) FieldError {
	return FieldError{Code: code, Path: "$", Message: msg}
}

var yamlLine = regexp.MustCompile(`^yaml: line (\d+): `)

// syntaxErr turns a YAML parse error into CV1001, keeping its line number.
func syntaxErr(err error) FieldError {
	fe := docErr(CodeSyntax, err.Error())
	if m := yamlLine.FindStringSubmatch(fe.Message); m != nil {
		fe.Line, _ = strconv.Atoi(m[1])
		fe.Column = 1
		fe.Message = strings.TrimPrefix(fe.Message, m[0])
	}
	return fe
}
