package spec

// Interface is any interface: physical, management, loopback, SVI,
// subinterface, port-channel or tunnel.
type Interface struct {
	Name               string          `json:"name" req:"true" key:"true"`
	Description        string          `json:"description,omitempty"`
	Enabled            *bool           `json:"enabled,omitempty"`
	Mode               string          `json:"mode,omitempty" enum:"access|trunk|routed"`
	AccessVLAN         int             `json:"access_vlan,omitempty" fmt:"vlan"`
	VoiceVLAN          int             `json:"voice_vlan,omitempty" fmt:"vlan"`
	TrunkVLANs         []int           `json:"trunk_vlans,omitempty" fmt:"vlan"`
	NativeVLAN         int             `json:"native_vlan,omitempty" fmt:"vlan"`
	Speed              string          `json:"speed,omitempty" enum:"auto|10|100|1000|2500|5000|10000|25000|40000|100000"`
	Duplex             string          `json:"duplex,omitempty" enum:"auto|full|half"`
	MTU                int             `json:"mtu,omitempty"`
	IPv4               *IPv4           `json:"ipv4,omitempty"`
	IPv6               *IPv6           `json:"ipv6,omitempty"`
	DHCPClient         bool            `json:"dhcp_client,omitempty"`
	Unnumbered         string          `json:"unnumbered,omitempty"`
	HelperAddresses    []string        `json:"helper_addresses,omitempty" fmt:"ip"`
	VRF                string          `json:"vrf,omitempty"`
	EncapsulationDot1Q int             `json:"encapsulation_dot1q,omitempty" fmt:"vlan"`
	ChannelGroup       *ChannelGroup   `json:"channel_group,omitempty"`
	ACLIn              string          `json:"acl_in,omitempty"`
	ACLOut             string          `json:"acl_out,omitempty"`
	NAT                string          `json:"nat,omitempty" enum:"inside|outside"`
	QoS                *InterfaceQoS   `json:"qos,omitempty"`
	PoE                *PoE            `json:"poe,omitempty"`
	PortSecurity       *PortSecurity   `json:"port_security,omitempty"`
	StormControl       *StormControl   `json:"storm_control,omitempty"`
	SpanningTree       *PortSTP        `json:"spanning_tree,omitempty"`
	Dot1X              *Dot1X          `json:"dot1x,omitempty"`
	UDLD               string          `json:"udld,omitempty" enum:"normal|aggressive|disable"`
	BFD                *BFD            `json:"bfd,omitempty"`
	OSPF               *InterfaceOSPF  `json:"ospf,omitempty"`
	EIGRP              *InterfaceEIGRP `json:"eigrp,omitempty"`
	HSRP               []FHRPGroup     `json:"hsrp,omitempty"`
	VRRP               []FHRPGroup     `json:"vrrp,omitempty"`
	Tunnel             *Tunnel         `json:"tunnel,omitempty"`
}

// IPv4 addressing.
type IPv4 struct {
	Address   string   `json:"address,omitempty" fmt:"cidr"`
	Secondary []string `json:"secondary,omitempty" fmt:"cidr"`
}

// IPv6 addressing.
type IPv6 struct {
	Addresses []string `json:"addresses,omitempty" fmt:"cidr"`
	LinkLocal string   `json:"link_local,omitempty"`
}

// ChannelGroup bundles a member into a port-channel.
type ChannelGroup struct {
	ID   int    `json:"id" req:"true"`
	Mode string `json:"mode,omitempty" enum:"active|passive|on"`
}

// InterfaceQoS binds QoS settings.
type InterfaceQoS struct {
	Trust            string `json:"trust,omitempty" enum:"dscp|cos|none"`
	ServicePolicyIn  string `json:"service_policy_in,omitempty"`
	ServicePolicyOut string `json:"service_policy_out,omitempty"`
}

// PoE port settings.
type PoE struct {
	Enabled  bool `json:"enabled"`
	MaxWatts int  `json:"max_watts,omitempty"`
}

// PortSecurity settings.
type PortSecurity struct {
	Enabled   bool   `json:"enabled"`
	MaxMAC    int    `json:"max_mac,omitempty"`
	Violation string `json:"violation,omitempty" enum:"protect|restrict|shutdown"`
	Sticky    bool   `json:"sticky,omitempty"`
}

// StormControl thresholds.
type StormControl struct {
	BroadcastPct float64 `json:"broadcast_pct,omitempty"`
	MulticastPct float64 `json:"multicast_pct,omitempty"`
	UnicastPct   float64 `json:"unicast_pct,omitempty"`
	Action       string  `json:"action,omitempty" enum:"trap|shutdown"`
}

// PortSTP is per-port spanning tree.
type PortSTP struct {
	Portfast  *bool `json:"portfast,omitempty"`
	BPDUGuard *bool `json:"bpduguard,omitempty"`
}

// Dot1X is 802.1X / MAB port authentication.
type Dot1X struct {
	Enabled     bool   `json:"enabled"`
	MAB         bool   `json:"mab,omitempty"`
	HostMode    string `json:"host_mode,omitempty" enum:"single-host|multi-host|multi-auth|multi-domain"`
	PortControl string `json:"port_control,omitempty" enum:"auto|force-authorized|force-unauthorized"`
}

// BFD timers.
type BFD struct {
	IntervalMS int `json:"interval_ms" req:"true"`
	MinRxMS    int `json:"min_rx_ms" req:"true"`
	Multiplier int `json:"multiplier" req:"true"`
}

// InterfaceOSPF places an interface in OSPF.
type InterfaceOSPF struct {
	Process     int    `json:"process" req:"true"`
	Area        any    `json:"area" req:"true"`
	NetworkType string `json:"network_type,omitempty" enum:"broadcast|point-to-point|non-broadcast|point-to-multipoint"`
	Cost        int    `json:"cost,omitempty"`
	BFD         bool   `json:"bfd,omitempty"`
}

// InterfaceEIGRP places an interface in named-mode EIGRP.
type InterfaceEIGRP struct {
	Name    string `json:"name" req:"true"`
	Passive bool   `json:"passive,omitempty"`
}

// FHRPGroup is an HSRP or VRRP group.
type FHRPGroup struct {
	Group    int        `json:"group" key:"true"`
	Version  int        `json:"version,omitempty" enum:"1|2|3"`
	VIP      string     `json:"vip" req:"true" fmt:"ip"`
	Priority int        `json:"priority,omitempty"`
	Preempt  bool       `json:"preempt,omitempty"`
	Track    []TrackRef `json:"track,omitempty"`
	Auth     string     `json:"auth,omitempty" secret:"true"`
}

// TrackRef ties an FHRP group to a track object.
type TrackRef struct {
	Object    int `json:"object" req:"true"`
	Decrement int `json:"decrement,omitempty"`
}

// Tunnel settings for GRE, IPsec VTI and DMVPN tunnels.
type Tunnel struct {
	Type         string     `json:"type" req:"true" enum:"gre|ipsec-vti|dmvpn"`
	Source       string     `json:"source" req:"true"`
	Destination  string     `json:"destination,omitempty" fmt:"ip"`
	Keepalive    *Keepalive `json:"keepalive,omitempty"`
	IPsecProfile string     `json:"ipsec_profile,omitempty"`
	NHRP         *NHRP      `json:"nhrp,omitempty"`
	VRF          string     `json:"vrf,omitempty"`
}

// Keepalive for GRE.
type Keepalive struct {
	PeriodS int `json:"period_s" req:"true"`
	Retries int `json:"retries,omitempty"`
}

// NHRP settings for DMVPN.
type NHRP struct {
	NetworkID int    `json:"network_id" req:"true"`
	Auth      string `json:"auth,omitempty" secret:"true"`
	Role      string `json:"role" req:"true" enum:"hub|spoke"`
	NHS       []NHS  `json:"nhs,omitempty"`
	Shortcut  bool   `json:"shortcut,omitempty"`
	Redirect  bool   `json:"redirect,omitempty"`
}

// NHS is a next-hop server for a DMVPN spoke.
type NHS struct {
	NHS       string `json:"nhs" req:"true" fmt:"ip"`
	NBMA      string `json:"nbma" req:"true" fmt:"ip"`
	Multicast bool   `json:"multicast,omitempty"`
}
