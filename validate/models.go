package validate

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/spec/ext"
)

// ModelProfile describes what one hardware model can do. Values come from
// vendor datasheets; Verified is false until each value has been checked
// against its cited source, and findings from unverified profiles are
// reported as warnings only.
type ModelProfile struct {
	APIVersion     string                   `yaml:"apiVersion" json:"apiVersion"`
	Kind           string                   `yaml:"kind" json:"kind"`
	Name           string                   `yaml:"name" json:"name"`
	Models         []string                 `yaml:"models" json:"models"`
	Platform       string                   `yaml:"platform" json:"platform"`
	Verified       bool                     `yaml:"verified" json:"verified"`
	Source         ProfileSource            `yaml:"source" json:"source"`
	Notes          string                   `yaml:"notes,omitempty" json:"notes,omitempty"`
	Ports          []PortRule               `yaml:"ports,omitempty" json:"ports,omitempty"`
	PoEBudgetWatts int                      `yaml:"poe_budget_watts,omitempty" json:"poe_budget_watts,omitempty"`
	Stack          StackLimits              `yaml:"stack,omitempty" json:"stack,omitempty"`
	Licenses       map[string]LicenseLimits `yaml:"licenses,omitempty" json:"licenses,omitempty"`
	Software       SoftwareLimits           `yaml:"software,omitempty" json:"software,omitempty"`
	Features       FeatureLimits            `yaml:"features,omitempty" json:"features,omitempty"`
	Scale          map[string]int           `yaml:"scale,omitempty" json:"scale,omitempty"`

	ports []*portMatcher
}

// ProfileSource cites where the values came from.
type ProfileSource struct {
	URL     string `yaml:"url" json:"url"`
	Checked string `yaml:"checked" json:"checked"`
}

// PortRule is a pattern such as "GigabitEthernet{1-8}/0/{1-48}".
type PortRule struct {
	Pattern string `yaml:"pattern" json:"pattern"`
	PoE     bool   `yaml:"poe,omitempty" json:"poe,omitempty"`
	Module  string `yaml:"module,omitempty" json:"module,omitempty"`
}

// StackLimits for stackable models.
type StackLimits struct {
	MaxMembers       int  `yaml:"max_members,omitempty" json:"max_members,omitempty"`
	StackwiseVirtual bool `yaml:"stackwise_virtual,omitempty" json:"stackwise_virtual,omitempty"`
}

// LicenseLimits lists features a license tier does not include.
type LicenseLimits struct {
	Disallow []string `yaml:"disallow,omitempty" json:"disallow,omitempty"`
}

// SoftwareLimits lists supported releases and feature minimums.
type SoftwareLimits struct {
	Supported         []string          `yaml:"supported,omitempty" json:"supported,omitempty"`
	Recommended       string            `yaml:"recommended,omitempty" json:"recommended,omitempty"`
	FeatureMinVersion map[string]string `yaml:"feature_min_version,omitempty" json:"feature_min_version,omitempty"`
}

// FeatureLimits lists features the hardware cannot run.
type FeatureLimits struct {
	Unsupported []string `yaml:"unsupported,omitempty" json:"unsupported,omitempty"`
}

// Catalog maps (platform, model) to profiles.
type Catalog struct {
	byModel map[string]*ModelProfile
	list    []*ModelProfile
}

// Lookup returns the profile for a model on a platform, or nil.
func (c *Catalog) Lookup(platform, model string) *ModelProfile {
	return c.byModel[modelKey(platform, model)]
}

// Profiles returns all profiles sorted by name.
func (c *Catalog) Profiles() []*ModelProfile { return c.list }

// LoadCatalog reads the model profiles (*.yaml) at the root of fsys, or the
// profiles of every registered platform when fsys is nil.
func LoadCatalog(fsys fs.FS) (*Catalog, error) {
	cat, issues := loadCatalog(fsys)
	if len(issues) > 0 {
		return cat, fmt.Errorf("%s: %s", issues[0].Path, issues[0].Message)
	}
	return cat, nil
}

// loadCatalog reads *.yaml at the root of fsys, or the profiles of every
// registered platform when fsys is nil. A profile must name a registered
// platform, and a platform's own profiles must name that platform.
func loadCatalog(fsys fs.FS) (*Catalog, []Issue) {
	cat := &Catalog{byModel: map[string]*ModelProfile{}, list: []*ModelProfile{}}
	var issues []Issue
	bad := func(file, format string, args ...any) {
		issues = append(issues, Issue{Code: CodeModelCatalog, Severity: SeverityError, Path: file,
			Message: fmt.Sprintf(format, args...)})
	}
	if fsys != nil {
		cat.read(fsys, ".", "", bad)
	} else {
		for _, p := range registeredPlatforms() {
			if d, ok := lookupPlatform(p); ok && d.Models != nil {
				cat.read(d.Models, ".", p, bad)
			}
		}
	}
	sort.Slice(cat.list, func(i, j int) bool { return cat.list[i].Name < cat.list[j].Name })
	return cat, issues
}

// read adds the profiles in dir of fsys. With owner set, each profile must
// be for that platform, and paths in findings name the platform's plugin.
func (cat *Catalog) read(fsys fs.FS, dir, owner string, bad func(file, format string, args ...any)) {
	where := func(name string) string {
		if owner == "" {
			return path.Join(dir, name)
		}
		return owner + ":" + path.Join(dir, name)
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		bad(where(""), "read model catalog: %v", err)
		return
	}
	for _, e := range entries {
		if e.IsDir() || path.Ext(e.Name()) != ".yaml" {
			continue
		}
		file := where(e.Name())
		b, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			bad(file, "read: %v", err)
			continue
		}
		var p ModelProfile
		dec := yaml.NewDecoder(bytes.NewReader(b))
		dec.KnownFields(true)
		if err := dec.Decode(&p); err != nil {
			bad(file, "parse: %v", err)
			continue
		}
		if p.Kind != "ModelProfile" || p.Name == "" || len(p.Models) == 0 {
			bad(file, "profile needs kind ModelProfile, a name and models")
			continue
		}
		if _, registered := lookupPlatform(p.Platform); !registered {
			// A shared catalog may hold profiles for vendors this build leaves
			// out. Their devices fail with CV3007; the profile is not needed.
			if _, known := ext.VendorOf(p.Platform); known && owner == "" {
				continue
			}
			bad(file, "profile names platform %q, which is not in this build", p.Platform)
			continue
		}
		if owner != "" && p.Platform != owner {
			bad(file, "profile is for %s but ships with the %s plugin", p.Platform, owner)
			continue
		}
		ok := true
		for _, r := range p.Ports {
			m, err := compilePort(r)
			if err != nil {
				bad(file, "port pattern %q: %v", r.Pattern, err)
				ok = false
				break
			}
			p.ports = append(p.ports, m)
		}
		if !ok {
			continue
		}
		for _, m := range p.Models {
			if prev, dup := cat.byModel[modelKey(p.Platform, m)]; dup {
				bad(file, "model %s on %s already defined by profile %s", m, p.Platform, prev.Name)
				ok = false
			}
		}
		if !ok {
			continue
		}
		pp := p
		for _, m := range p.Models {
			cat.byModel[modelKey(p.Platform, m)] = &pp
		}
		cat.list = append(cat.list, &pp)
	}
}

// modelKey keys a profile by platform and model: two vendors may profile
// the same hardware SKU.
func modelKey(platform, model string) string { return platform + "\x00" + strings.ToUpper(model) }

type portMatcher struct {
	rule   PortRule
	re     *regexp.Regexp
	ranges [][2]int
}

var rePortRange = regexp.MustCompile(`\{(\d+)-(\d+)\}`)

func compilePort(r PortRule) (*portMatcher, error) {
	m := &portMatcher{rule: r}
	var sb strings.Builder
	sb.WriteString("^")
	last := 0
	for _, loc := range rePortRange.FindAllStringSubmatchIndex(r.Pattern, -1) {
		sb.WriteString(regexp.QuoteMeta(r.Pattern[last:loc[0]]))
		sb.WriteString(`(\d+)`)
		lo, _ := strconv.Atoi(r.Pattern[loc[2]:loc[3]])
		hi, _ := strconv.Atoi(r.Pattern[loc[4]:loc[5]])
		if lo > hi {
			return nil, fmt.Errorf("range {%d-%d} is reversed", lo, hi)
		}
		m.ranges = append(m.ranges, [2]int{lo, hi})
		last = loc[1]
	}
	sb.WriteString(regexp.QuoteMeta(r.Pattern[last:]))
	sb.WriteString("$")
	if strings.ContainsAny(r.Pattern[last:], "{}") || strings.Count(r.Pattern, "{") != len(m.ranges) {
		return nil, fmt.Errorf("use {low-high} for numeric ranges")
	}
	m.re = regexp.MustCompile(sb.String())
	return m, nil
}

func (m *portMatcher) match(name string) bool {
	sub := m.re.FindStringSubmatch(name)
	if sub == nil {
		return false
	}
	for i, r := range m.ranges {
		n, _ := strconv.Atoi(sub[i+1])
		if n < r[0] || n > r[1] {
			return false
		}
	}
	return true
}

// MatchPort returns the port rule a physical interface name matches, or nil.
func (p *ModelProfile) MatchPort(name string) *PortRule {
	for _, m := range p.ports {
		if m.match(name) {
			r := m.rule
			return &r
		}
	}
	return nil
}

// IsVirtualInterface reports whether name is a logical interface (not a
// port) on a registered platform.
func IsVirtualInterface(plat, name string) bool {
	d, ok := lookupPlatform(plat)
	return ok && d.VirtualInterface != nil && d.VirtualInterface.MatchString(name)
}

// CompareVersions compares dotted and Cisco-style versions ("17.12.4", "15.2(7)E9",
// "10.4(3)"). It returns -1, 0 or 1. Trailing zero parts are ignored, so
// "10.3" equals "10.3.0".
func CompareVersions(a, b string) int {
	ta, tb := trimZeros(versionTokens(a)), trimZeros(versionTokens(b))
	for i := 0; i < len(ta) || i < len(tb); i++ {
		var x, y string
		if i < len(ta) {
			x = ta[i]
		}
		if i < len(tb) {
			y = tb[i]
		}
		if c := compareToken(x, y); c != 0 {
			return c
		}
	}
	return 0
}

var reVerTok = regexp.MustCompile(`\d+|[A-Za-z]+`)

func versionTokens(v string) []string { return reVerTok.FindAllString(v, -1) }

// trimZeros drops trailing all-zero number parts: "10.3.0" compares as "10.3".
func trimZeros(t []string) []string {
	for len(t) > 0 && strings.Trim(t[len(t)-1], "0") == "" {
		t = t[:len(t)-1]
	}
	return t
}

func compareToken(x, y string) int {
	xn, xe := strconv.Atoi(x)
	yn, ye := strconv.Atoi(y)
	switch {
	case xe == nil && ye == nil:
		return cmpInt(xn, yn)
	case x == "":
		return -1
	case y == "":
		return 1
	case xe == nil: // numbers sort after letters
		return 1
	case ye == nil:
		return -1
	default:
		return strings.Compare(strings.ToLower(x), strings.ToLower(y))
	}
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// versionMatches reports whether v matches a pattern: a train such as
// "17.12.x", an exact release such as "17.12.4", or a classic IOS train such
// as "15.2(7)E", which also matches its rebuilds such as "15.2(7)E9",
// "15.2(7)E10" and lettered ones such as "15.2(7)E0s". A pattern that ends in a digit never takes a suffix, so "1.2.3" does
// not match "1.2.34".
func versionMatches(v, pattern string) bool {
	if p, ok := strings.CutSuffix(pattern, ".x"); ok {
		return v == p || strings.HasPrefix(v, p+".") || strings.HasPrefix(v, p+"(")
	}
	if v == pattern {
		return true
	}
	if pattern == "" || !isASCIILetter(pattern[len(pattern)-1]) {
		return false
	}
	// A rebuild is digits, then optional lowercase letters: E9, E10, M12a, E0s.
	rebuild, ok := strings.CutPrefix(v, pattern)
	digits := strings.TrimRight(rebuild, "abcdefghijklmnopqrstuvwxyz")
	return ok && digits != "" && strings.Trim(digits, "0123456789") == ""
}

// trainFloor is the oldest release a version pattern covers: "17.12.x"
// gives "17.12"; an exact release or a classic IOS train is its own floor.
func trainFloor(pattern string) string { return strings.TrimSuffix(pattern, ".x") }

// trainHas reports whether the releases a version pattern covers are at least
// min: all of them, or some (the train's later releases reach min).
func trainHas(pattern, min string) (all, some bool) {
	all = CompareVersions(trainFloor(pattern), min) >= 0
	return all, all || versionMatches(min, pattern)
}

// isASCIILetter is ASCII only on purpose: unicode.IsLetter accepts some
// non-ASCII bytes.
func isASCIILetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
