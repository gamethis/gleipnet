package spec

// Intent is the desired configuration of one device (or a reusable group).
// Every section is optional; an absent section is left untouched on the device
// unless Scope is "full".
type Intent struct {
	Scope      string             `json:"scope,omitempty" enum:"merge|full"`
	System     *System            `json:"system,omitempty"`
	Management *Management        `json:"management,omitempty"`
	AAA        *AAA               `json:"aaa,omitempty"`
	Layer2     *Layer2            `json:"layer2,omitempty"`
	Stacking   *Stacking          `json:"stacking,omitempty"`
	Interfaces Managed[Interface] `json:"interfaces,omitempty"`
	Routing    *Routing           `json:"routing,omitempty"`
	Security   *Security          `json:"security,omitempty"`
	VPN        *VPN               `json:"vpn,omitempty"`
	NAT        *NAT               `json:"nat,omitempty"`
	Services   *Services          `json:"services,omitempty"`
	QoS        *QoS               `json:"qos,omitempty"`
	Visibility *Visibility        `json:"visibility,omitempty"`
	NXOS       *NXOS              `json:"nxos,omitempty"`
	Native     *Native            `json:"native,omitempty"`
}

// ---------- system and management ----------

// System holds device-wide identity and service settings.
type System struct {
	Hostname     string          `json:"hostname,omitempty" fmt:"hostname"`
	DomainName   string          `json:"domain_name,omitempty"`
	DomainLookup *bool           `json:"domain_lookup,omitempty"`
	NameServers  []string        `json:"name_servers,omitempty" fmt:"ip"`
	Timezone     *Timezone       `json:"timezone,omitempty"`
	Banners      *Banners        `json:"banners,omitempty"`
	Services     *SystemServices `json:"services,omitempty"`
	Archive      *Archive        `json:"archive,omitempty"`
}

// Timezone sets the clock zone and optional summer time.
type Timezone struct {
	Name        string      `json:"name" req:"true"`
	OffsetHours int         `json:"offset_hours,omitempty"`
	SummerTime  *SummerTime `json:"summer_time,omitempty"`
}

// SummerTime is a recurring daylight-saving rule.
type SummerTime struct {
	Name      string `json:"name" req:"true"`
	Recurring bool   `json:"recurring,omitempty"`
}

// Banners are login, MOTD and exec banners.
type Banners struct {
	Login string `json:"login,omitempty"`
	MOTD  string `json:"motd,omitempty"`
	Exec  string `json:"exec,omitempty"`
}

// SystemServices are "service ..." options.
type SystemServices struct {
	PasswordEncryption *bool  `json:"password_encryption,omitempty"`
	TimestampsLog      string `json:"timestamps_log,omitempty" enum:"datetime|datetime-msec|uptime"`
	TimestampsDebug    string `json:"timestamps_debug,omitempty" enum:"datetime|datetime-msec|uptime"`
}

// Archive configures config archiving.
type Archive struct {
	Path        string `json:"path" req:"true"`
	Maximum     int    `json:"maximum,omitempty"`
	WriteMemory bool   `json:"write_memory,omitempty"`
}

// Management covers device management-plane access.
type Management struct {
	SSH      *SSH   `json:"ssh,omitempty"`
	HTTP     *HTTP  `json:"http,omitempty"`
	RESTCONF *bool  `json:"restconf,omitempty"`
	NETCONF  *bool  `json:"netconf,omitempty"`
	NXAPI    *bool  `json:"nxapi,omitempty"`
	GNMI     *GNMI  `json:"gnmi,omitempty"`
	Lines    *Lines `json:"lines,omitempty"`
}

// SSH server settings.
type SSH struct {
	Version         int    `json:"version,omitempty" enum:"2"`
	TimeoutS        int    `json:"timeout_s,omitempty"`
	Retries         int    `json:"retries,omitempty"`
	SourceInterface string `json:"source_interface,omitempty"`
}

// HTTP server settings.
type HTTP struct {
	Server         *bool  `json:"server,omitempty"`
	SecureServer   *bool  `json:"secure_server,omitempty"`
	Authentication string `json:"authentication,omitempty" enum:"local|aaa"`
}

// GNMI server settings.
type GNMI struct {
	Enabled    bool   `json:"enabled,omitempty"`
	Port       int    `json:"port,omitempty"`
	Secure     bool   `json:"secure,omitempty"`
	Trustpoint string `json:"trustpoint,omitempty"`
}

// Lines are console and vty line settings.
type Lines struct {
	Console *Line     `json:"console,omitempty"`
	VTY     []VTYLine `json:"vty,omitempty"`
}

// Line is a console line.
type Line struct {
	ExecTimeoutMin int    `json:"exec_timeout_min,omitempty"`
	Login          string `json:"login,omitempty" enum:"local|aaa"`
}

// VTYLine is a range of vty lines.
type VTYLine struct {
	Range          string   `json:"range" req:"true" key:"true"`
	TransportInput []string `json:"transport_input,omitempty" enum:"ssh|telnet|none"`
	AccessClassIn  string   `json:"access_class_in,omitempty"`
	ExecTimeoutMin int      `json:"exec_timeout_min,omitempty"`
}

// ---------- AAA ----------

// AAA covers users, servers and method lists.
type AAA struct {
	NewModel       *bool         `json:"new_model,omitempty"`
	EnableSecret   string        `json:"enable_secret,omitempty" secret:"true"`
	Users          Managed[User] `json:"users,omitempty"`
	TACACS         *ServerSet    `json:"tacacs,omitempty"`
	RADIUS         *ServerSet    `json:"radius,omitempty"`
	Authentication *MethodLists  `json:"authentication,omitempty"`
	Authorization  *MethodLists  `json:"authorization,omitempty"`
	Accounting     *MethodLists  `json:"accounting,omitempty"`
}

// User is a local account.
type User struct {
	Name      string `json:"name" req:"true" key:"true"`
	Privilege int    `json:"privilege,omitempty"`
	Secret    string `json:"secret,omitempty" secret:"true"`
	Role      string `json:"role,omitempty"`
}

// ServerSet is a list of TACACS+ or RADIUS servers and their groups.
type ServerSet struct {
	Servers Managed[AAAServer] `json:"servers,omitempty"`
	Groups  []AAAGroup         `json:"groups,omitempty"`
}

// AAAServer is one TACACS+ or RADIUS server.
type AAAServer struct {
	Name     string `json:"name" req:"true" key:"true"`
	Address  string `json:"address" req:"true" fmt:"ip"`
	Key      string `json:"key,omitempty" secret:"true"`
	AuthPort int    `json:"auth_port,omitempty"`
	AcctPort int    `json:"acct_port,omitempty"`
	Port     int    `json:"port,omitempty"`
}

// AAAGroup is a named server group.
type AAAGroup struct {
	Name            string   `json:"name" req:"true" key:"true"`
	Servers         []string `json:"servers" req:"true"`
	SourceInterface string   `json:"source_interface,omitempty"`
	VRF             string   `json:"vrf,omitempty"`
}

// MethodLists holds method lists by service.
type MethodLists struct {
	Login    []MethodList `json:"login,omitempty"`
	Enable   []MethodList `json:"enable,omitempty"`
	Dot1x    []MethodList `json:"dot1x,omitempty"`
	Exec     []MethodList `json:"exec,omitempty"`
	Network  []MethodList `json:"network,omitempty"`
	Commands []MethodList `json:"commands,omitempty"`
}

// MethodList is one AAA method list.
type MethodList struct {
	List    string   `json:"list" req:"true"`
	Level   int      `json:"level,omitempty"`
	Record  string   `json:"record,omitempty" enum:"start-stop|stop-only|none"`
	Methods []string `json:"methods" req:"true"`
}

// ---------- layer 2 ----------

// Layer2 covers switching features.
type Layer2 struct {
	VTPMode         string           `json:"vtp_mode,omitempty" enum:"transparent|server|client|off"`
	VLANs           Managed[VLAN]    `json:"vlans,omitempty"`
	SpanningTree    *SpanningTree    `json:"spanning_tree,omitempty"`
	LACP            *LACP            `json:"lacp,omitempty"`
	LLDP            *Toggle          `json:"lldp,omitempty"`
	CDP             *Toggle          `json:"cdp,omitempty"`
	MACAddressTable *MACAddressTable `json:"mac_address_table,omitempty"`
	DHCPSnooping    *DHCPSnooping    `json:"dhcp_snooping,omitempty"`
	ARPInspection   *ARPInspection   `json:"arp_inspection,omitempty"`
	IPSourceGuard   *IPSourceGuard   `json:"ip_source_guard,omitempty"`
}

// VLAN is one VLAN.
type VLAN struct {
	ID          int          `json:"id" req:"true" key:"true" fmt:"vlan"`
	Name        string       `json:"name,omitempty"`
	State       string       `json:"state,omitempty" enum:"active|suspend"`
	PrivateVLAN *PrivateVLAN `json:"private_vlan,omitempty"`
}

// PrivateVLAN configures a private VLAN role.
type PrivateVLAN struct {
	Type         string `json:"type" req:"true" enum:"primary|isolated|community"`
	Associations []int  `json:"associations,omitempty" fmt:"vlan"`
}

// SpanningTree global settings.
type SpanningTree struct {
	Mode             string        `json:"mode,omitempty" enum:"pvst|rapid-pvst|mst"`
	Priorities       []STPPriority `json:"priorities,omitempty"`
	PortfastDefault  *bool         `json:"portfast_default,omitempty"`
	BPDUGuardDefault *bool         `json:"bpduguard_default,omitempty"`
	LoopGuardDefault *bool         `json:"loopguard_default,omitempty"`
}

// STPPriority sets bridge priority for a VLAN list.
type STPPriority struct {
	VLANs    string `json:"vlans" req:"true" fmt:"vlanlist"`
	Priority int    `json:"priority"`
}

// LACP global settings.
type LACP struct {
	SystemPriority int `json:"system_priority,omitempty"`
}

// Toggle is an on/off feature.
type Toggle struct {
	Enabled bool `json:"enabled"`
}

// MACAddressTable settings.
type MACAddressTable struct {
	AgingTimeS int         `json:"aging_time_s,omitempty"`
	Static     []StaticMAC `json:"static,omitempty"`
}

// StaticMAC is a static MAC entry.
type StaticMAC struct {
	MAC       string `json:"mac" req:"true" fmt:"mac" key:"true"`
	VLAN      int    `json:"vlan" req:"true" fmt:"vlan"`
	Interface string `json:"interface" req:"true"`
}

// DHCPSnooping settings.
type DHCPSnooping struct {
	Enabled           bool     `json:"enabled,omitempty"`
	VLANs             string   `json:"vlans,omitempty" fmt:"vlanlist"`
	TrustedInterfaces []string `json:"trusted_interfaces,omitempty"`
}

// ARPInspection settings.
type ARPInspection struct {
	VLANs             string   `json:"vlans,omitempty" fmt:"vlanlist"`
	TrustedInterfaces []string `json:"trusted_interfaces,omitempty"`
}

// IPSourceGuard settings.
type IPSourceGuard struct {
	Interfaces []string `json:"interfaces,omitempty"`
}

// Stacking covers StackWise member priorities and StackWise Virtual.
type Stacking struct {
	Members          []StackMember     `json:"members,omitempty"`
	StackwiseVirtual *StackwiseVirtual `json:"stackwise_virtual,omitempty"`
}

// StackMember sets one stack member's priority.
type StackMember struct {
	Number   int `json:"number" req:"true" key:"true"`
	Priority int `json:"priority,omitempty"`
}

// StackwiseVirtual configures a StackWise Virtual pair.
type StackwiseVirtual struct {
	Domain   int      `json:"domain" req:"true"`
	Links    []string `json:"links,omitempty"`
	DADLinks []string `json:"dad_links,omitempty"`
}
