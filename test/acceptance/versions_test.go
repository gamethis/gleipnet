package acceptance

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/validate"
)

// Vendor version matrix (ADR-0016). One case per platform; each release
// train a model profile lists in software.supported is a subtest, read at run
// time from GET /v1/models, so a new train or a new model gets coverage
// without editing this file.

// versionCases maps each platform to its validator-matrix case. A platform
// with model profiles that is missing here fails TestVersionMatrixCoverage.
var versionCases = map[string]string{
	"iosxe": "ACC-VER-001",
	"nxos":  "ACC-VER-002",
	"iosxr": "ACC-VER-003",
	"ios":   "ACC-VER-004",
	"frr":   "ACC-VER-005",
}

type profile struct {
	Name     string   `json:"name"`
	Models   []string `json:"models"`
	Platform string   `json:"platform"`
	Verified bool     `json:"verified"`
	Source   struct {
		URL     string `json:"url"`
		Checked string `json:"checked"`
	} `json:"source"`
	Software struct {
		Supported   []string `json:"supported"`
		Recommended string   `json:"recommended"`
	} `json:"software"`
}

func modelProfiles(t *testing.T) []profile {
	t.Helper()
	base := serve(t, "--insecure-http")
	resp, err := http.Get(base + "/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/models: status %d", resp.StatusCode)
	}
	var out []profile
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("GET /v1/models: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("GET /v1/models returned no profiles")
	}
	return out
}

// sampleVersion turns a train pattern into a version inside it:
// "10.7.x" -> "10.7.1"; a classic IOS train ends in a letter and takes a
// rebuild number, "15.2(7)E" -> "15.2(7)E1"; an exact version is returned
// unchanged.
func sampleVersion(train string) string {
	if p, ok := strings.CutSuffix(train, ".x"); ok {
		return p + ".1"
	}
	if n := len(train); n > 0 && (train[n-1] >= 'a' && train[n-1] <= 'z' || train[n-1] >= 'A' && train[n-1] <= 'Z') {
		return train + "1"
	}
	return train
}

// fixtureDoc is a parsed ConfigSet and the file it came from.
type fixtureDoc struct {
	path string
	root *yaml.Node
}

func (f fixtureDoc) clone() *yaml.Node {
	var n yaml.Node
	b, _ := yaml.Marshal(f.root)
	_ = yaml.Unmarshal(b, &n)
	return &n
}

func mapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func mapSet(m *yaml.Node, key string, v *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = v
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

func mapEnsure(m *yaml.Node, key string) *yaml.Node {
	if v := mapGet(m, key); v != nil && v.Kind == yaml.MappingNode {
		return v
	}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	mapSet(m, key, v)
	return v
}

func devicesOf(doc *yaml.Node) []*yaml.Node {
	root := doc
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		root = root.Content[0]
	}
	if d := mapGet(root, "devices"); d != nil && d.Kind == yaml.SequenceNode {
		return d.Content
	}
	return nil
}

func modelIn(p profile, model string) bool {
	for _, m := range p.Models {
		if strings.EqualFold(m, model) {
			return true
		}
	}
	return false
}

// matching returns the devices in doc whose target matches p.
func matching(doc *yaml.Node, p profile) []*yaml.Node {
	var out []*yaml.Node
	for _, d := range devicesOf(doc) {
		tg := mapGet(d, "target")
		if pl, m := mapGet(tg, "platform"), mapGet(tg, "model"); pl != nil && m != nil && pl.Value == p.Platform && modelIn(p, m.Value) {
			out = append(out, d)
		}
	}
	return out
}

// fixtureFor finds a valid fixture holding a device of profile p. Invalid
// fixtures and demos that are meant to fail are skipped. Directories are
// searched in order, all-fields first because those files use the most
// version-gated features; os.ReadDir sorts the files in each.
func fixtureFor(t *testing.T, p profile) (fixtureDoc, bool) {
	t.Helper()
	var files []string
	for _, dir := range []string{
		filepath.Join(repoRoot(), "test", "acceptance", "testdata", "all-fields"),
		filepath.Join(repoRoot(), "testdata", "configs"),
		filepath.Join(repoRoot(), "demo"),
	} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
				files = append(files, filepath.Join(dir, e.Name()))
			}
		}
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var n yaml.Node
		if yaml.Unmarshal(b, &n) != nil || len(matching(&n, p)) == 0 {
			continue
		}
		if rep, _ := validateJSON(t, f); rep.Errors == 0 {
			return fixtureDoc{path: f, root: &n}, true
		}
	}
	return fixtureDoc{}, false
}

func validateDoc(t *testing.T, doc *yaml.Node) report {
	t.Helper()
	b, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	r := run(t, strings.NewReader(string(b)), "validate", "-f", "-", "--output", "json")
	var rep report
	if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil {
		t.Fatalf("report is not JSON (exit %d): %v\n%s%s", r.code, err, r.stdout, r.stderr)
	}
	return rep
}

func setVersion(devs []*yaml.Node, v string) {
	for _, d := range devs {
		mapSet(mapGet(d, "target"), "software_version", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v, Style: yaml.DoubleQuotedStyle})
	}
}

func deviceName(d *yaml.Node) string { return mapGet(mapGet(d, "target"), "device").Value }

// versionIssue reports whether rep has CV5102 on target.software_version of dev.
func versionIssue(rep report, dev string) bool {
	for _, i := range rep.Issues {
		if i.Code == "CV5102" && i.Device == dev && strings.HasSuffix(i.Path, "target.software_version") {
			return true
		}
	}
	return false
}

// issueKey identifies an issue for comparing reports.
func issueKey(code, severity, device, path string) string {
	return code + " " + severity + " " + device + " " + path
}

// issueSet is every issue except CV5102 on target.software_version, so runs
// at different trains can be compared.
func issueSet(rep report) map[string]bool {
	s := map[string]bool{}
	for _, i := range rep.Issues {
		if i.Code == "CV5102" && strings.HasSuffix(i.Path, "target.software_version") {
			continue
		}
		s[issueKey(i.Code, i.Severity, i.Device, i.Path)] = true
	}
	return s
}

var needsRE = regexp.MustCompile(`needs software (\S+) or later; device runs (\S+)`)

// minVersionIssues returns the CV5102 feature-minimum issues in rep. Each must
// name a minimum above the version the device runs; an issue claiming a
// minimum at or below it fails the test.
func minVersionIssues(t *testing.T, rep report) map[string]bool {
	t.Helper()
	s := map[string]bool{}
	for _, i := range rep.Issues {
		m := needsRE.FindStringSubmatch(i.Message)
		if i.Code != "CV5102" || m == nil {
			continue
		}
		if validate.CompareVersions(m[2], m[1]) >= 0 {
			t.Errorf("%s: %s claims minimum %s but the device runs %s", i.Device, i.Path, m[1], m[2])
		}
		s[issueKey(i.Code, i.Severity, i.Device, i.Path)] = true
	}
	return s
}

// injectUnsupported adds a config type the platform cannot run, for CV3002.
func injectUnsupported(d *yaml.Node, platform string) {
	intent := mapEnsure(d, "intent")
	if platform == "iosxe" {
		native := mapEnsure(intent, "native")
		var entry yaml.Node
		_ = yaml.Unmarshal([]byte("[{dn: sys/fm/lldp, body: {}}]"), &entry)
		mapSet(native, "nxapi", entry.Content[0])
		return
	}
	mapSet(mapEnsure(intent, "management"), "restconf", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
}

// requireNew fails unless rep has an issue with code on dev that base does not.
// Matching on the device and against the baseline stops a CV3002 the fixture
// already carries, or one on another device, from passing for the injected one.
func requireNew(t *testing.T, rep, base report, code, dev, what string) {
	t.Helper()
	had := issueSet(base)
	for _, i := range rep.Issues {
		if i.Code == code && i.Device == dev && !had[issueKey(i.Code, i.Severity, i.Device, i.Path)] {
			return
		}
	}
	t.Errorf("%s: %s was not rejected with a new %s", dev, what, code)
}

// platformOf returns the platform whose validator-matrix case is id.
func platformOf(t *testing.T, id string) string {
	t.Helper()
	for pl, c := range versionCases {
		if c == id {
			return pl
		}
	}
	t.Fatalf("%s is not in versionCases", id)
	return ""
}

func versionMatrix(t *testing.T, platform string) {
	profiles := modelProfiles(t)
	var mine []profile
	for _, p := range profiles {
		if p.Platform == platform {
			mine = append(mine, p)
		}
	}
	if len(mine) == 0 {
		t.Fatalf("no model profile for platform %s", platform)
	}
	trains := 0
	for _, p := range mine {
		if len(p.Software.Supported) == 0 {
			t.Errorf("profile %s (%s) lists no software.supported trains (ADR-0016 vendor version matrix)", p.Name, platform)
			continue
		}
		if p.Source.URL == "" || p.Source.Checked == "" {
			t.Errorf("profile %s lists supported trains without source.url and source.checked (ADR-0016: trains need a cited vendor page and check date)", p.Name)
		}
		fx, ok := fixtureFor(t, p)
		if !ok {
			t.Errorf("profile %s: no valid fixture has a %s device of models %v", p.Name, platform, p.Models)
			continue
		}
		base := validateDoc(t, fx.root)
		want, baseMin := issueSet(base), minVersionIssues(t, base)
		for _, train := range p.Software.Supported {
			trains++
			t.Run(p.Name+"/"+train, func(t *testing.T) {
				v := sampleVersion(train)
				doc := fx.clone()
				devs := matching(doc, p)
				setVersion(devs, v)
				rep := validateDoc(t, doc)
				for _, d := range devs {
					if versionIssue(rep, deviceName(d)) {
						t.Errorf("%s at %s: CV5102 on a supported train", deviceName(d), v)
					}
				}
				got, newer := issueSet(rep), minVersionIssues(t, rep)
				for k := range got {
					if !want[k] && !newer[k] {
						t.Errorf("%s: train %s adds issue %s", filepath.Base(fx.path), train, k)
					}
				}
				for k := range want {
					if !got[k] && !baseMin[k] {
						t.Errorf("%s: train %s drops issue %s", filepath.Base(fx.path), train, k)
					}
				}
				// CV3002 does not depend on the version; the ADR checks it per train.
				bad := fx.clone()
				bd := matching(bad, p)
				setVersion(bd, v)
				injectUnsupported(bd[0], platform)
				requireNew(t, validateDoc(t, bad), base, "CV3002", deviceName(bd[0]),
					"a config type "+platform+" cannot run at "+v)
			})
		}
		t.Run(p.Name+"/unsupported-release", func(t *testing.T) {
			doc := fx.clone()
			devs := matching(doc, p)
			setVersion(devs, "0.0.1")
			rep := validateDoc(t, doc)
			for _, d := range devs {
				if !versionIssue(rep, deviceName(d)) {
					t.Errorf("%s at 0.0.1: want CV5102 on target.software_version", deviceName(d))
				}
			}
			for _, i := range rep.Issues {
				if i.Code != "CV5102" || !strings.HasSuffix(i.Path, "target.software_version") {
					continue
				}
				// CV5102 is an error from a verified profile, a warning from an unverified one.
				if want := map[bool]string{true: "error", false: "warning"}[p.Verified]; i.Severity != want {
					t.Errorf("%s at 0.0.1: CV5102 is %s, want %s (profile verified=%v)", i.Device, i.Severity, want, p.Verified)
				}
			}
			if p.Verified && rep.Valid {
				t.Error("verified profile: an unsupported release must make the config invalid")
			}
		})
	}
	t.Logf("%s: %d profiles, %d trains", platform, len(mine), trains)
}

// TestVersionMatrixCoverage fails when the validator serves a platform that
// has no ACC-VER case, a case maps to a platform with no profile, or a case
// is still planned though its platform's profiles list trains.
func TestVersionMatrixCoverage(t *testing.T) {
	seen := map[string]bool{}
	withTrains := map[string]string{}
	for _, p := range modelProfiles(t) {
		seen[p.Platform] = true
		if len(p.Software.Supported) > 0 {
			withTrains[p.Platform] = p.Name
		}
		if _, ok := versionCases[p.Platform]; !ok {
			t.Errorf("platform %s has model profiles but no ACC-VER case in versionCases", p.Platform)
		}
	}
	for pl, id := range versionCases {
		if !seen[pl] {
			t.Errorf("%s: platform %s has no model profile", id, pl)
		}
	}
	status := map[string]string{}
	for _, k := range loadCatalog(t).Cases {
		status[k.ID] = k.Status
	}
	for pl, id := range versionCases {
		st, ok := status[id]
		switch {
		case !ok:
			t.Errorf("platform %s: case %s is not in catalog.yaml", pl, id)
		case st != "implemented" && withTrains[pl] != "":
			// The ADR keeps a case planned only until its profiles carry trains.
			t.Errorf("platform %s: profile %s lists trains but %s is %s; implement it", pl, withTrains[pl], id, st)
		}
	}
}

func TestSampleVersion(t *testing.T) {
	for in, want := range map[string]string{
		"10.7.x":   "10.7.1",
		"17.12.4":  "17.12.4",
		"10.4(3)":  "10.4(3)",
		"15.2(7)E": "15.2(7)E1",
	} {
		if got := sampleVersion(in); got != want {
			t.Errorf("sampleVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestACCVER001(t *testing.T) { versionMatrix(t, platformOf(t, "ACC-VER-001")) }

func TestACCVER002(t *testing.T) { versionMatrix(t, platformOf(t, "ACC-VER-002")) }

func TestACCVER003(t *testing.T) { versionMatrix(t, platformOf(t, "ACC-VER-003")) }

func TestACCVER004(t *testing.T) { versionMatrix(t, platformOf(t, "ACC-VER-004")) }

func TestACCVER005(t *testing.T) { versionMatrix(t, platformOf(t, "ACC-VER-005")) }
