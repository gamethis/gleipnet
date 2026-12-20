package spec

// Services covers NTP, syslog, SNMP, DHCP and DNS.
type Services struct {
	NTP        *NTP        `json:"ntp,omitempty"`
	Syslog     *Syslog     `json:"syslog,omitempty"`
	SNMP       *SNMP       `json:"snmp,omitempty"`
	DHCPServer *DHCPServer `json:"dhcp_server,omitempty"`
	DHCPRelay  *DHCPRelay  `json:"dhcp_relay,omitempty"`
}

// NTP settings.
type NTP struct {
	SourceInterface string             `json:"source_interface,omitempty"`
	VRF             string             `json:"vrf,omitempty"`
	Authenticate    bool               `json:"authenticate,omitempty"`
	Keys            []NTPKey           `json:"keys,omitempty"`
	Servers         Managed[NTPServer] `json:"servers,omitempty"`
}

// NTPKey is an NTP authentication key.
type NTPKey struct {
	ID        int    `json:"id" req:"true" key:"true"`
	Algorithm string `json:"algorithm" req:"true" enum:"md5|hmac-sha1|hmac-sha256"`
	Key       string `json:"key" req:"true" secret:"true"`
	Trusted   bool   `json:"trusted,omitempty"`
}

// NTPServer is one NTP server.
type NTPServer struct {
	Address string `json:"address" req:"true" key:"true" fmt:"ip"`
	Prefer  bool   `json:"prefer,omitempty"`
	Key     int    `json:"key,omitempty"`
	VRF     string `json:"vrf,omitempty"`
}

// Syslog settings.
type Syslog struct {
	SourceInterface string              `json:"source_interface,omitempty"`
	Severity        string              `json:"severity,omitempty" enum:"emergencies|alerts|critical|errors|warnings|notifications|informational|debugging"`
	Buffered        *SyslogBuffer       `json:"buffered,omitempty"`
	Console         string              `json:"console,omitempty" enum:"emergencies|alerts|critical|errors|warnings|notifications|informational|debugging|disable"`
	Hosts           Managed[SyslogHost] `json:"hosts,omitempty"`
}

// SyslogBuffer is the local log buffer.
type SyslogBuffer struct {
	Size     int    `json:"size,omitempty"`
	Severity string `json:"severity,omitempty" enum:"emergencies|alerts|critical|errors|warnings|notifications|informational|debugging"`
}

// SyslogHost is a remote syslog collector.
type SyslogHost struct {
	Address   string `json:"address" req:"true" key:"true" fmt:"ip"`
	Transport string `json:"transport,omitempty" enum:"udp|tcp|tls"`
	Port      int    `json:"port,omitempty"`
	VRF       string `json:"vrf,omitempty"`
	Severity  string `json:"severity,omitempty" enum:"emergencies|alerts|critical|errors|warnings|notifications|informational|debugging"`
}

// SNMP settings. Communities and v3 keys are secret refs.
type SNMP struct {
	Location    string            `json:"location,omitempty"`
	Contact     string            `json:"contact,omitempty"`
	Communities []SNMPCommunity   `json:"communities,omitempty"`
	Views       []SNMPView        `json:"views,omitempty"`
	V3Groups    []SNMPGroup       `json:"v3_groups,omitempty"`
	V3Users     Managed[SNMPUser] `json:"v3_users,omitempty"`
	TrapHosts   []SNMPTrapHost    `json:"trap_hosts,omitempty"`
	Traps       []string          `json:"traps,omitempty"`
}

// SNMPCommunity is a v2c community (name is a secret ref).
type SNMPCommunity struct {
	Name   string `json:"name" req:"true" key:"true" secret:"true"`
	Access string `json:"access" req:"true" enum:"ro|rw"`
	ACL    string `json:"acl,omitempty"`
}

// SNMPView is an SNMP view.
type SNMPView struct {
	Name     string `json:"name" req:"true"`
	OID      string `json:"oid" req:"true"`
	Included bool   `json:"included"`
}

// SNMPGroup is a v3 group.
type SNMPGroup struct {
	Name      string `json:"name" req:"true" key:"true"`
	Security  string `json:"security" req:"true" enum:"noauth|auth|priv"`
	ReadView  string `json:"read_view,omitempty"`
	WriteView string `json:"write_view,omitempty"`
}

// SNMPUser is a v3 user.
type SNMPUser struct {
	Name  string   `json:"name" req:"true" key:"true"`
	Group string   `json:"group" req:"true"`
	Auth  *SNMPKey `json:"auth,omitempty"`
	Priv  *SNMPKey `json:"priv,omitempty"`
}

// SNMPKey is an auth or privacy key.
type SNMPKey struct {
	Protocol string `json:"protocol" req:"true" enum:"md5|sha|sha-256|sha-384|sha-512|des|3des|aes128|aes192|aes256"`
	Key      string `json:"key" req:"true" secret:"true"`
}

// SNMPTrapHost receives traps or informs.
type SNMPTrapHost struct {
	Address   string `json:"address" req:"true" key:"true" fmt:"ip"`
	Version   string `json:"version" req:"true" enum:"2c|3"`
	User      string `json:"user,omitempty"`
	Community string `json:"community,omitempty" secret:"true"`
	Security  string `json:"security,omitempty" enum:"noauth|auth|priv"`
}

// DHCPServer settings.
type DHCPServer struct {
	Excluded []AddressRange `json:"excluded,omitempty"`
	Pools    []DHCPPool     `json:"pools,omitempty"`
}

// AddressRange is an inclusive IPv4 range.
type AddressRange struct {
	Start string `json:"start" req:"true" fmt:"ipv4"`
	End   string `json:"end" req:"true" fmt:"ipv4"`
}

// DHCPPool is one DHCP pool.
type DHCPPool struct {
	Name          string   `json:"name" req:"true" key:"true"`
	Network       string   `json:"network" req:"true" fmt:"prefix"`
	DefaultRouter []string `json:"default_router,omitempty" fmt:"ipv4"`
	DNS           []string `json:"dns,omitempty" fmt:"ip"`
	Domain        string   `json:"domain,omitempty"`
	LeaseDays     int      `json:"lease_days,omitempty"`
}

// DHCPRelay global settings.
type DHCPRelay struct {
	InformationOption bool `json:"information_option,omitempty"`
}

// QoS holds class maps and policy maps.
type QoS struct {
	ClassMaps  []ClassMap  `json:"class_maps,omitempty"`
	PolicyMaps []PolicyMap `json:"policy_maps,omitempty"`
}

// ClassMap is a QoS class map.
type ClassMap struct {
	Name     string       `json:"name" req:"true" key:"true"`
	MatchAny []ClassMatch `json:"match_any,omitempty"`
	MatchAll []ClassMatch `json:"match_all,omitempty"`
}

// ClassMatch is one match clause.
type ClassMatch struct {
	DSCP []string `json:"dscp,omitempty"`
	COS  []int    `json:"cos,omitempty"`
	ACL  string   `json:"acl,omitempty"`
}

// PolicyMap is a QoS policy map.
type PolicyMap struct {
	Name    string        `json:"name" req:"true" key:"true"`
	Classes []PolicyClass `json:"classes" req:"true"`
}

// PolicyClass is one class within a policy map.
type PolicyClass struct {
	Class         string  `json:"class" req:"true" key:"true"`
	Set           *QoSSet `json:"set,omitempty"`
	Police        *Police `json:"police,omitempty"`
	BandwidthPct  int     `json:"bandwidth_pct,omitempty"`
	PriorityLevel int     `json:"priority_level,omitempty"`
	Shape         *Shape  `json:"shape,omitempty"`
}

// QoSSet marks traffic.
type QoSSet struct {
	DSCP string `json:"dscp,omitempty"`
	COS  int    `json:"cos,omitempty"`
}

// Police rate-limits traffic.
type Police struct {
	CIRBPS int64 `json:"cir_bps" req:"true"`
}

// Shape shapes traffic.
type Shape struct {
	AverageBPS int64 `json:"average_bps" req:"true"`
}

// Visibility covers NetFlow, sFlow, SPAN and telemetry.
type Visibility struct {
	NetFlow   *NetFlow   `json:"netflow,omitempty"`
	SFlow     *SFlow     `json:"sflow,omitempty"`
	SPAN      []SPAN     `json:"span,omitempty"`
	Telemetry *Telemetry `json:"telemetry,omitempty"`
}

// NetFlow is Flexible NetFlow.
type NetFlow struct {
	Records   []FlowRecord   `json:"records,omitempty"`
	Exporters []FlowExporter `json:"exporters,omitempty"`
	Monitors  []FlowMonitor  `json:"monitors,omitempty"`
}

// FlowRecord defines match and collect fields.
type FlowRecord struct {
	Name    string   `json:"name" req:"true" key:"true"`
	Match   []string `json:"match" req:"true"`
	Collect []string `json:"collect,omitempty"`
}

// FlowExporter sends flows to a collector.
type FlowExporter struct {
	Name         string `json:"name" req:"true" key:"true"`
	Destination  string `json:"destination" req:"true" fmt:"ip"`
	TransportUDP int    `json:"transport_udp" req:"true"`
	Source       string `json:"source,omitempty"`
	VRF          string `json:"vrf,omitempty"`
}

// FlowMonitor ties a record and exporters to interfaces.
type FlowMonitor struct {
	Name       string             `json:"name" req:"true" key:"true"`
	Record     string             `json:"record" req:"true"`
	Exporters  []string           `json:"exporters,omitempty"`
	Interfaces []MonitorInterface `json:"interfaces,omitempty"`
}

// MonitorInterface applies a flow monitor in one direction.
type MonitorInterface struct {
	Name      string `json:"name" req:"true"`
	Direction string `json:"direction" req:"true" enum:"input|output"`
}

// SFlow (NX-OS) settings.
type SFlow struct {
	Collector    string   `json:"collector" req:"true" fmt:"ip"`
	Port         int      `json:"port,omitempty"`
	SamplingRate int      `json:"sampling_rate,omitempty"`
	Interfaces   []string `json:"interfaces,omitempty"`
}

// SPAN is a monitor session.
type SPAN struct {
	Session     int          `json:"session" req:"true" key:"true"`
	Type        string       `json:"type" req:"true" enum:"local|rspan|erspan-source|erspan-destination"`
	Source      []SPANSource `json:"source" req:"true"`
	Destination string       `json:"destination" req:"true"`
}

// SPANSource is a monitored interface or VLAN.
type SPANSource struct {
	Interface string `json:"interface,omitempty"`
	VLAN      int    `json:"vlan,omitempty" fmt:"vlan"`
	Direction string `json:"direction,omitempty" enum:"rx|tx|both"`
}

// Telemetry holds model-driven telemetry subscriptions.
type Telemetry struct {
	Subscriptions []TelemetrySubscription `json:"subscriptions,omitempty"`
}

// TelemetrySubscription is a dial-out subscription.
type TelemetrySubscription struct {
	ID       int               `json:"id" req:"true" key:"true"`
	XPath    string            `json:"xpath" req:"true"`
	PeriodCS int               `json:"period_cs" req:"true"`
	Receiver TelemetryReceiver `json:"receiver" req:"true"`
}

// TelemetryReceiver is the collector of a subscription.
type TelemetryReceiver struct {
	Address  string `json:"address" req:"true" fmt:"ip"`
	Port     int    `json:"port" req:"true"`
	Protocol string `json:"protocol" req:"true" enum:"grpc-tcp|grpc-tls|netconf"`
}

// NXOS holds NX-OS-only features.
type NXOS struct {
	Features  []string   `json:"features,omitempty"`
	VPC       *VPC       `json:"vpc,omitempty"`
	VXLANEVPN *VXLANEVPN `json:"vxlan_evpn,omitempty"`
}

// VPC is an NX-OS vPC domain.
type VPC struct {
	Domain        int    `json:"domain" req:"true"`
	PeerKeepalive string `json:"peer_keepalive" req:"true" fmt:"ip"`
	KeepaliveVRF  string `json:"keepalive_vrf,omitempty"`
	PeerLink      string `json:"peer_link" req:"true"`
	RolePriority  int    `json:"role_priority,omitempty"`
}

// VXLANEVPN is NX-OS VXLAN with an EVPN control plane.
type VXLANEVPN struct {
	SourceInterface   string `json:"source_interface" req:"true"`
	AnycastGatewayMAC string `json:"anycast_gateway_mac,omitempty" fmt:"mac"`
	VNIs              []VNI  `json:"vnis,omitempty"`
}

// VNI maps a VLAN or VRF to a VXLAN network identifier.
type VNI struct {
	VNI                int    `json:"vni" req:"true" key:"true"`
	VLAN               int    `json:"vlan,omitempty" fmt:"vlan"`
	VRF                string `json:"vrf,omitempty"`
	MulticastGroup     string `json:"multicast_group,omitempty" fmt:"ipv4"`
	IngressReplication bool   `json:"ingress_replication,omitempty"`
}

// Native is the escape hatch for config the typed resources do not model.
type Native struct {
	YANG  []NativeYANG  `json:"yang,omitempty"`
	NXAPI []NativeNXAPI `json:"nxapi,omitempty"`
	CLI   []string      `json:"cli,omitempty"`
}

// NativeYANG is a raw YANG edit (RESTCONF, NETCONF or gNMI).
type NativeYANG struct {
	Path  string `json:"path" req:"true" key:"true"`
	Op    string `json:"op" req:"true" enum:"merge|replace|delete"`
	Value any    `json:"value,omitempty"`
}

// NativeNXAPI is a raw NX-API DME object.
type NativeNXAPI struct {
	DN   string `json:"dn" req:"true" key:"true"`
	Body any    `json:"body,omitempty"`
}
