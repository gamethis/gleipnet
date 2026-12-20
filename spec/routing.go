package spec

// Routing covers VRFs, static and dynamic routing, policy, tracking, MPLS and multicast.
type Routing struct {
	IPRouting      *bool                `json:"ip_routing,omitempty"`
	IPv6Routing    *bool                `json:"ipv6_routing,omitempty"`
	VRFs           Managed[VRF]         `json:"vrfs,omitempty"`
	StaticRoutes   Managed[StaticRoute] `json:"static_routes,omitempty"`
	OSPF           []OSPF               `json:"ospf,omitempty"`
	OSPFv3         []OSPF               `json:"ospfv3,omitempty"`
	EIGRP          []EIGRP              `json:"eigrp,omitempty"`
	ISIS           []ISIS               `json:"isis,omitempty"`
	BGP            *BGP                 `json:"bgp,omitempty"`
	Policy         *Policy              `json:"policy,omitempty"`
	FHRPTracking   *Tracking            `json:"fhrp_tracking,omitempty"`
	MPLS           *MPLS                `json:"mpls,omitempty"`
	SegmentRouting *SegmentRouting      `json:"segment_routing,omitempty"`
	Multicast      *Multicast           `json:"multicast,omitempty"`
}

// VRF definition.
type VRF struct {
	Name            string        `json:"name" req:"true" key:"true"`
	RD              string        `json:"rd,omitempty"`
	RouteTargets    *RouteTargets `json:"route_targets,omitempty"`
	AddressFamilies []string      `json:"address_families,omitempty" enum:"ipv4|ipv6"`
}

// RouteTargets import/export lists.
type RouteTargets struct {
	Import []string `json:"import,omitempty"`
	Export []string `json:"export,omitempty"`
}

// StaticRoute is an IPv4 or IPv6 static route.
type StaticRoute struct {
	Prefix   string `json:"prefix" req:"true" fmt:"prefix"`
	NextHop  string `json:"next_hop" req:"true" fmt:"nexthop"`
	Name     string `json:"name,omitempty"`
	Distance int    `json:"distance,omitempty"`
	Track    int    `json:"track,omitempty"`
	VRF      string `json:"vrf,omitempty"`
}

// OSPF process (also used for OSPFv3).
type OSPF struct {
	Process          int            `json:"process" req:"true" key:"true"`
	RouterID         string         `json:"router_id,omitempty" fmt:"ipv4"`
	VRF              string         `json:"vrf,omitempty"`
	PassiveDefault   bool           `json:"passive_default,omitempty"`
	NoPassive        []string       `json:"no_passive,omitempty"`
	Areas            []OSPFArea     `json:"areas,omitempty"`
	Redistribute     []Redistribute `json:"redistribute,omitempty"`
	DefaultOriginate bool           `json:"default_originate,omitempty"`
}

// OSPFArea settings.
type OSPFArea struct {
	ID   any    `json:"id" req:"true"`
	Type string `json:"type,omitempty" enum:"normal|stub|totally-stub|nssa"`
}

// Redistribute imports routes from another protocol.
type Redistribute struct {
	Protocol string `json:"protocol" req:"true" enum:"connected|static|ospf|eigrp|bgp|isis"`
	Process  int    `json:"process,omitempty"`
	RouteMap string `json:"route_map,omitempty"`
}

// EIGRP named-mode instance.
type EIGRP struct {
	Name     string   `json:"name" req:"true" key:"true"`
	ASN      int      `json:"asn" req:"true"`
	AF       string   `json:"af,omitempty" enum:"ipv4|ipv6"`
	RouterID string   `json:"router_id,omitempty" fmt:"ipv4"`
	Networks []string `json:"networks,omitempty" fmt:"cidr"`
}

// ISIS instance.
type ISIS struct {
	Tag        string   `json:"tag" req:"true" key:"true"`
	NET        string   `json:"net" req:"true"`
	Level      string   `json:"level,omitempty" enum:"level-1|level-2|level-1-2"`
	Interfaces []string `json:"interfaces,omitempty"`
}

// BGP instance.
type BGP struct {
	ASN                int64                `json:"asn" req:"true"`
	RouterID           string               `json:"router_id,omitempty" fmt:"ipv4"`
	LogNeighborChanges bool                 `json:"log_neighbor_changes,omitempty"`
	Timers             *BGPTimers           `json:"timers,omitempty"`
	PeerGroups         []PeerGroup          `json:"peer_groups,omitempty"`
	Neighbors          Managed[BGPNeighbor] `json:"neighbors,omitempty"`
	AddressFamilies    []BGPAddressFamily   `json:"address_families,omitempty"`
}

// BGPTimers keepalive/hold.
type BGPTimers struct {
	KeepaliveS int `json:"keepalive_s" req:"true"`
	HoldS      int `json:"hold_s" req:"true"`
}

// PeerGroup is a BGP peer group / template.
type PeerGroup struct {
	Name          string `json:"name" req:"true" key:"true"`
	RemoteAS      int64  `json:"remote_as,omitempty"`
	UpdateSource  string `json:"update_source,omitempty"`
	SendCommunity string `json:"send_community,omitempty" enum:"standard|extended|both"`
}

// BGPNeighbor is one BGP peer.
type BGPNeighbor struct {
	Address      string `json:"address" req:"true" key:"true" fmt:"ip"`
	RemoteAS     int64  `json:"remote_as,omitempty"`
	PeerGroup    string `json:"peer_group,omitempty"`
	Description  string `json:"description,omitempty"`
	UpdateSource string `json:"update_source,omitempty"`
	EBGPMultihop int    `json:"ebgp_multihop,omitempty"`
	Password     string `json:"password,omitempty" secret:"true"`
	BFD          bool   `json:"bfd,omitempty"`
	Shutdown     bool   `json:"shutdown,omitempty"`
	VRF          string `json:"vrf,omitempty"`
}

// BGPAddressFamily settings, optionally per VRF.
type BGPAddressFamily struct {
	AFI          string         `json:"afi" req:"true" enum:"ipv4-unicast|ipv6-unicast|vpnv4|vpnv6|l2vpn-evpn"`
	VRF          string         `json:"vrf,omitempty"`
	Networks     []string       `json:"networks,omitempty" fmt:"prefix"`
	Aggregates   []Aggregate    `json:"aggregates,omitempty"`
	Redistribute []Redistribute `json:"redistribute,omitempty"`
	Neighbors    []AFNeighbor   `json:"neighbors,omitempty"`
}

// Aggregate address.
type Aggregate struct {
	Prefix      string `json:"prefix" req:"true" fmt:"prefix"`
	SummaryOnly bool   `json:"summary_only,omitempty"`
}

// AFNeighbor is per-address-family neighbor policy.
type AFNeighbor struct {
	Address       string `json:"address" req:"true" key:"true" fmt:"ip"`
	Activate      *bool  `json:"activate,omitempty"`
	RouteMapIn    string `json:"route_map_in,omitempty"`
	RouteMapOut   string `json:"route_map_out,omitempty"`
	PrefixListIn  string `json:"prefix_list_in,omitempty"`
	PrefixListOut string `json:"prefix_list_out,omitempty"`
	MaximumPrefix int    `json:"maximum_prefix,omitempty"`
}

// Policy holds routing policy objects.
type Policy struct {
	PrefixLists    []PrefixList    `json:"prefix_lists,omitempty"`
	CommunityLists []CommunityList `json:"community_lists,omitempty"`
	ASPathLists    []ASPathList    `json:"as_path_lists,omitempty"`
	RouteMaps      []RouteMap      `json:"route_maps,omitempty"`
	PBR            []PBRPolicy     `json:"pbr,omitempty"`
}

// PrefixList is a named prefix list.
type PrefixList struct {
	Name    string            `json:"name" req:"true" key:"true"`
	Entries []PrefixListEntry `json:"entries" req:"true"`
}

// PrefixListEntry is one sequence of a prefix list.
type PrefixListEntry struct {
	Seq    int    `json:"seq" req:"true" key:"true"`
	Action string `json:"action" req:"true" enum:"permit|deny"`
	Prefix string `json:"prefix" req:"true" fmt:"prefix"`
	GE     int    `json:"ge,omitempty"`
	LE     int    `json:"le,omitempty"`
}

// CommunityList is a named community list.
type CommunityList struct {
	Name    string           `json:"name" req:"true" key:"true"`
	Type    string           `json:"type,omitempty" enum:"standard|expanded"`
	Entries []CommunityEntry `json:"entries" req:"true"`
}

// CommunityEntry is one community list line.
type CommunityEntry struct {
	Action    string `json:"action" req:"true" enum:"permit|deny"`
	Community string `json:"community" req:"true"`
}

// ASPathList is a named AS-path access list.
type ASPathList struct {
	Name    string        `json:"name" req:"true" key:"true"`
	Entries []ASPathEntry `json:"entries" req:"true"`
}

// ASPathEntry is one AS-path regex line.
type ASPathEntry struct {
	Action string `json:"action" req:"true" enum:"permit|deny"`
	Regex  string `json:"regex" req:"true"`
}

// RouteMap is a named route map.
type RouteMap struct {
	Name    string          `json:"name" req:"true" key:"true"`
	Entries []RouteMapEntry `json:"entries" req:"true"`
}

// RouteMapEntry is one route-map sequence.
type RouteMapEntry struct {
	Seq    int            `json:"seq" req:"true" key:"true"`
	Action string         `json:"action" req:"true" enum:"permit|deny"`
	Match  *RouteMapMatch `json:"match,omitempty"`
	Set    *RouteMapSet   `json:"set,omitempty"`
}

// RouteMapMatch clauses.
type RouteMapMatch struct {
	PrefixList    string `json:"prefix_list,omitempty"`
	CommunityList string `json:"community_list,omitempty"`
	ASPathList    string `json:"as_path_list,omitempty"`
	ACL           string `json:"acl,omitempty"`
	Tag           int    `json:"tag,omitempty"`
}

// RouteMapSet clauses.
type RouteMapSet struct {
	LocalPreference int      `json:"local_preference,omitempty"`
	MED             int      `json:"med,omitempty"`
	ASPathPrepend   []int64  `json:"as_path_prepend,omitempty"`
	Community       []string `json:"community,omitempty"`
	NextHop         string   `json:"next_hop,omitempty" fmt:"ip"`
	Weight          int      `json:"weight,omitempty"`
	Tag             int      `json:"tag,omitempty"`
}

// PBRPolicy is a policy-based routing route map applied to interfaces.
type PBRPolicy struct {
	Name       string          `json:"name" req:"true" key:"true"`
	Entries    []RouteMapEntry `json:"entries" req:"true"`
	Interfaces []string        `json:"interfaces,omitempty"`
}

// Tracking holds IP SLA operations and track objects.
type Tracking struct {
	IPSLA []IPSLA       `json:"ip_sla,omitempty"`
	Track []TrackObject `json:"track,omitempty"`
}

// IPSLA is one IP SLA operation.
type IPSLA struct {
	ID              int          `json:"id" req:"true" key:"true"`
	Type            string       `json:"type" req:"true" enum:"icmp-echo|tcp-connect|udp-jitter|http"`
	Destination     string       `json:"destination" req:"true" fmt:"ip"`
	SourceInterface string       `json:"source_interface,omitempty"`
	FrequencyS      int          `json:"frequency_s,omitempty"`
	Schedule        *SLASchedule `json:"schedule,omitempty"`
}

// SLASchedule for an IP SLA operation.
type SLASchedule struct {
	Life  string `json:"life,omitempty"`
	Start string `json:"start,omitempty"`
}

// TrackObject is a track object.
type TrackObject struct {
	ID         int    `json:"id" req:"true" key:"true"`
	Type       string `json:"type" req:"true" enum:"ip-sla|interface|route"`
	SLA        int    `json:"sla,omitempty"`
	Interface  string `json:"interface,omitempty"`
	State      string `json:"state,omitempty" enum:"reachability|state|line-protocol"`
	DelayDownS int    `json:"delay_down_s,omitempty"`
	DelayUpS   int    `json:"delay_up_s,omitempty"`
}

// MPLS settings.
type MPLS struct {
	LDP        *LDP     `json:"ldp,omitempty"`
	Interfaces []string `json:"interfaces,omitempty"`
}

// LDP settings.
type LDP struct {
	RouterID string `json:"router_id,omitempty"`
}

// SegmentRouting (SR-MPLS) settings.
type SegmentRouting struct {
	GlobalBlock string      `json:"global_block,omitempty"`
	PrefixSIDs  []PrefixSID `json:"prefix_sids,omitempty"`
}

// PrefixSID binds a prefix SID to an interface.
type PrefixSID struct {
	Interface string `json:"interface" req:"true" key:"true"`
	Index     int    `json:"index" req:"true"`
}

// Multicast settings.
type Multicast struct {
	Routing      bool          `json:"routing,omitempty"`
	PIM          *PIM          `json:"pim,omitempty"`
	IGMPSnooping *IGMPSnooping `json:"igmp_snooping,omitempty"`
}

// PIM settings.
type PIM struct {
	RPAddress  string   `json:"rp_address,omitempty" fmt:"ip"`
	Interfaces []string `json:"interfaces,omitempty"`
}

// IGMPSnooping settings.
type IGMPSnooping struct {
	Enabled      bool  `json:"enabled"`
	QuerierVLANs []int `json:"querier_vlans,omitempty" fmt:"vlan"`
}
