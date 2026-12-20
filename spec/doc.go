// Package spec defines the ciscoctl configuration model: a ConfigSet holds
// shared groups and many devices, and each device carries its target
// (identity, model, firmware), optional facts captured from the device, an
// optional firmware request and its intent.
//
// The Go types are the single source of truth. Struct tags drive strict
// loading and the generated JSON Schema:
//
//	json:"name,omitempty"  field name in YAML and JSON
//	req:"true"             field must be present and non-empty
//	enum:"a|b|c"           allowed string values
//	fmt:"ip"               value format checked by the validator
//	                       (ip, ipv4, cidr, prefix, vlan, vlanlist, mac,
//	                       hostname, nexthop, version)
//	key:"true"             value must be unique within its list
//	secret:"true"          value must be a secret reference, never a literal
//
// Load parses YAML or JSON, rejects unknown fields and wrong types with the
// path and line of each problem, and returns the typed ConfigSet.
package spec

// APIVersion is the only configuration API version this build understands.
const APIVersion = "ciscoctl/v1"

// SchemaVersion is the version of the schema the types describe.
const SchemaVersion = "v1"

// Kinds accepted by Load.
const (
	KindConfigSet = "ConfigSet"
)
