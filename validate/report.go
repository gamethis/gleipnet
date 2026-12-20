package validate

import (
	"sort"
)

// Severity of an Issue.
type Severity string

// Severities.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Issue is one finding.
type Issue struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Device   string   `json:"device,omitempty"`
	Path     string   `json:"path,omitempty"`
	Line     int      `json:"line,omitempty"`
	Column   int      `json:"column,omitempty"`
	Message  string   `json:"message"`
}

// DeviceResult summarises one device.
type DeviceResult struct {
	Device          string `json:"device"`
	Region          string `json:"region"`
	Platform        string `json:"platform"`
	Model           string `json:"model"`
	SoftwareVersion string `json:"software_version,omitempty"`
	ModelProfile    string `json:"model_profile,omitempty"`
	ProfileVerified bool   `json:"profile_verified"`
	InScope         bool   `json:"in_scope"`
	ResolvedSHA256  string `json:"resolved_sha256,omitempty"`
	Errors          int    `json:"errors"`
	Warnings        int    `json:"warnings"`
}

// Report is the result of a validation run.
type Report struct {
	Valid            bool           `json:"valid"`
	Strict           bool           `json:"strict"`
	Region           string         `json:"region,omitempty"`
	SchemaVersion    string         `json:"schema_version"`
	ValidatorVersion string         `json:"validator_version"`
	Errors           int            `json:"errors"`
	Warnings         int            `json:"warnings"`
	Devices          []DeviceResult `json:"devices"`
	Issues           []Issue        `json:"issues"`
}

// finish sorts issues, counts them and sets Valid.
func (r *Report) finish() {
	sort.SliceStable(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.Device != b.Device {
			return a.Device < b.Device
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Code < b.Code
	})
	idx := map[string]int{}
	for i, d := range r.Devices {
		idx[d.Device] = i
	}
	r.Errors, r.Warnings = 0, 0
	for _, is := range r.Issues {
		i, ok := idx[is.Device]
		if is.Severity == SeverityError {
			r.Errors++
			if ok {
				r.Devices[i].Errors++
			}
		} else {
			r.Warnings++
			if ok {
				r.Devices[i].Warnings++
			}
		}
	}
	r.Valid = r.Errors == 0 && (!r.Strict || r.Warnings == 0)
	if r.Devices == nil {
		r.Devices = []DeviceResult{}
	}
	if r.Issues == nil {
		r.Issues = []Issue{}
	}
}

// IssuesFor returns the issues of one device.
func (r *Report) IssuesFor(device string) []Issue {
	var out []Issue
	for _, is := range r.Issues {
		if is.Device == device {
			out = append(out, is)
		}
	}
	return out
}

// HasCode reports whether any issue carries code.
func (r *Report) HasCode(code string) bool {
	for _, is := range r.Issues {
		if is.Code == code {
			return true
		}
	}
	return false
}
