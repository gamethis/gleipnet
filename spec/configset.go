package spec

// ConfigSet is the top-level document: shared groups plus many devices.
type ConfigSet struct {
	APIVersion string            `json:"apiVersion" req:"true"`
	Kind       string            `json:"kind" req:"true" enum:"ConfigSet"`
	Metadata   Metadata          `json:"metadata,omitempty"`
	Groups     map[string]Intent `json:"groups,omitempty"`
	Devices    []Device          `json:"devices" req:"true"`
}

// Metadata carries free-form labels. ciscoctl never validates labels; it only
// echoes them into results so an upstream system can correlate.
type Metadata struct {
	Labels map[string]string `json:"labels,omitempty"`
}

// Device is one managed device.
type Device struct {
	Target   Target    `json:"target" req:"true"`
	Use      []string  `json:"use,omitempty"`
	Facts    *Facts    `json:"facts,omitempty"`
	Firmware *Firmware `json:"firmware,omitempty"`
	Intent   Intent    `json:"intent,omitempty"`
}

// Target identifies the device and the hardware, license and firmware the
// caller says it has. The validator applies model and firmware limits from it.
type Target struct {
	Device              string   `json:"device" req:"true" key:"true" fmt:"hostname"`
	Region              string   `json:"region" req:"true"`
	Site                string   `json:"site,omitempty"`
	Role                string   `json:"role,omitempty"`
	Platform            string   `json:"platform" req:"true" enum:"iosxe|nxos|iosxr|ios"`
	Mode                string   `json:"mode,omitempty" enum:"autonomous|controller"`
	Model               string   `json:"model" req:"true"`
	License             string   `json:"license,omitempty"`
	SoftwareVersion     string   `json:"software_version" req:"true" fmt:"version"`
	Serial              string   `json:"serial,omitempty"`
	MgmtAddress         string   `json:"mgmt_address" req:"true" fmt:"ip"`
	MgmtVRF             string   `json:"mgmt_vrf,omitempty"`
	TransportPreference []string `json:"transport_preference,omitempty" enum:"restconf|netconf|gnmi|nxapi-rest|nxapi-cli|sshcli"`
	TLSInsecure         bool     `json:"tls_insecure,omitempty"`
}

// Facts are read from the device by the poller. They are compared, never pushed.
type Facts struct {
	CapturedAt      string          `json:"captured_at,omitempty"`
	Serial          string          `json:"serial,omitempty"`
	SoftwareVersion string          `json:"software_version,omitempty" fmt:"version"`
	License         string          `json:"license,omitempty"`
	UptimeS         int64           `json:"uptime_s,omitempty"`
	Inventory       []InventoryItem `json:"inventory,omitempty"`
}

// InventoryItem is one hardware component reported by the device.
type InventoryItem struct {
	Slot   string `json:"slot,omitempty"`
	PID    string `json:"pid,omitempty"`
	Serial string `json:"serial,omitempty"`
}

// Firmware requests a software upgrade or downgrade.
type Firmware struct {
	TargetVersion string `json:"target_version" req:"true" fmt:"version"`
	Image         string `json:"image" req:"true"`
	SHA512        string `json:"sha512,omitempty"`
	InstallMode   string `json:"install_mode,omitempty" enum:"install|bundle"`
	Reload        string `json:"reload,omitempty" enum:"immediate|scheduled|manual"`
	ReloadWindow  string `json:"reload_window,omitempty"`
	KeepPrevious  bool   `json:"keep_previous,omitempty"`
}
