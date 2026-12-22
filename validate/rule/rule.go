// Package rule is the rule API shared by the validator and the vendor
// platform plugins (ADR-0056): severities, issues, the emitter and the
// catalog entry of an issue code.
//
// It depends only on the standard library. Package validate re-exports
// these types under their old names.
package rule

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

// Emitter reports one finding on the device being checked. Path is relative
// to the device ("intent.interfaces[0].name"); the validator adds the device
// prefix.
type Emitter func(code string, sev Severity, path, format string, args ...any)

// Info documents one issue code.
type Info struct {
	Code     string   `json:"code"`
	Layer    int      `json:"layer"`
	Severity Severity `json:"severity"`
	Summary  string   `json:"summary"`
}
