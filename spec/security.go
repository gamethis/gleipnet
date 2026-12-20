package spec

// Security covers ACLs, object groups, zone-based firewall, CoPP, uRPF and PKI.
type Security struct {
	ACLs           []ACL         `json:"acls,omitempty"`
	ObjectGroups   []ObjectGroup `json:"object_groups,omitempty"`
	ZoneFirewall   *ZoneFirewall `json:"zone_firewall,omitempty"`
	CoPP           *CoPP         `json:"copp,omitempty"`
	URPF           []URPF        `json:"urpf,omitempty"`
	PKITrustpoints []Trustpoint  `json:"pki_trustpoints,omitempty"`
}

// ACL is a named access list.
type ACL struct {
	Name    string     `json:"name" req:"true" key:"true"`
	Type    string     `json:"type" req:"true" enum:"ipv4-standard|ipv4-extended|ipv6"`
	Entries []ACLEntry `json:"entries" req:"true"`
}

// ACLEntry is one access-list line.
type ACLEntry struct {
	Seq         int        `json:"seq" req:"true" key:"true"`
	Action      string     `json:"action" req:"true" enum:"permit|deny|remark"`
	Protocol    string     `json:"protocol,omitempty"`
	Source      string     `json:"source,omitempty"`
	Destination string     `json:"destination,omitempty"`
	SrcPort     *PortMatch `json:"src_port,omitempty"`
	DstPort     *PortMatch `json:"dst_port,omitempty"`
	Remark      string     `json:"remark,omitempty"`
	Log         bool       `json:"log,omitempty"`
}

// PortMatch matches L4 ports.
type PortMatch struct {
	EQ    int   `json:"eq,omitempty"`
	GT    int   `json:"gt,omitempty"`
	LT    int   `json:"lt,omitempty"`
	Range []int `json:"range,omitempty"`
}

// ObjectGroup is a network or service object group.
type ObjectGroup struct {
	Name    string   `json:"name" req:"true" key:"true"`
	Type    string   `json:"type" req:"true" enum:"network|service"`
	Members []string `json:"members" req:"true"`
}

// ZoneFirewall is the zone-based firewall configuration.
type ZoneFirewall struct {
	Zones       []string     `json:"zones,omitempty"`
	ZoneMembers []ZoneMember `json:"zone_members,omitempty"`
	ZonePairs   []ZonePair   `json:"zone_pairs,omitempty"`
	Policies    []ZonePolicy `json:"policies,omitempty"`
}

// ZoneMember assigns an interface to a zone.
type ZoneMember struct {
	Interface string `json:"interface" req:"true" key:"true"`
	Zone      string `json:"zone" req:"true"`
}

// ZonePair binds an inspection policy between two zones.
type ZonePair struct {
	Source      string `json:"source" req:"true"`
	Destination string `json:"destination" req:"true"`
	Policy      string `json:"policy" req:"true"`
}

// ZonePolicy is an inspect policy map.
type ZonePolicy struct {
	Name    string            `json:"name" req:"true" key:"true"`
	Classes []ZonePolicyClass `json:"classes" req:"true"`
}

// ZonePolicyClass is one class action in a zone policy.
type ZonePolicyClass struct {
	Class  string `json:"class" req:"true"`
	Match  string `json:"match,omitempty"`
	Action string `json:"action" req:"true" enum:"inspect|pass|drop"`
}

// CoPP selects the control-plane policy.
type CoPP struct {
	Policy    string         `json:"policy,omitempty"`
	Overrides []CoPPOverride `json:"overrides,omitempty"`
}

// CoPPOverride changes the police rate of one class.
type CoPPOverride struct {
	Class   string `json:"class" req:"true" key:"true"`
	RatePPS int    `json:"rate_pps" req:"true"`
}

// URPF enables unicast RPF on an interface.
type URPF struct {
	Interface string `json:"interface" req:"true" key:"true"`
	Mode      string `json:"mode" req:"true" enum:"strict|loose"`
}

// Trustpoint is a PKI trustpoint. Certificates and keys are secret refs.
type Trustpoint struct {
	Name        string `json:"name" req:"true" key:"true"`
	Enrollment  string `json:"enrollment,omitempty" enum:"terminal|url|self-signed"`
	URL         string `json:"url,omitempty"`
	Certificate string `json:"certificate,omitempty" secret:"true"`
	PrivateKey  string `json:"private_key,omitempty" secret:"true"`
}

// VPN covers IKEv2, IPsec and FlexVPN.
type VPN struct {
	IKEv2   *IKEv2   `json:"ikev2,omitempty"`
	IPsec   *IPsec   `json:"ipsec,omitempty"`
	FlexVPN *FlexVPN `json:"flexvpn,omitempty"`
}

// IKEv2 configuration.
type IKEv2 struct {
	Proposals []IKEv2Proposal `json:"proposals,omitempty"`
	Policies  []IKEv2Policy   `json:"policies,omitempty"`
	Keyrings  []IKEv2Keyring  `json:"keyrings,omitempty"`
	Profiles  []IKEv2Profile  `json:"profiles,omitempty"`
}

// IKEv2Proposal lists crypto algorithms.
type IKEv2Proposal struct {
	Name       string   `json:"name" req:"true" key:"true"`
	Encryption []string `json:"encryption" req:"true"`
	Integrity  []string `json:"integrity,omitempty"`
	PRF        []string `json:"prf,omitempty"`
	Group      []int    `json:"group" req:"true"`
}

// IKEv2Policy selects proposals.
type IKEv2Policy struct {
	Name      string   `json:"name" req:"true" key:"true"`
	Proposals []string `json:"proposals" req:"true"`
}

// IKEv2Keyring holds peers and their pre-shared keys (as secret refs).
type IKEv2Keyring struct {
	Name  string        `json:"name" req:"true" key:"true"`
	Peers []KeyringPeer `json:"peers" req:"true"`
}

// KeyringPeer is one keyring peer.
type KeyringPeer struct {
	Name         string `json:"name" req:"true" key:"true"`
	Address      string `json:"address" req:"true"`
	PreSharedKey string `json:"pre_shared_key" req:"true" secret:"true"`
}

// IKEv2Profile ties identity, authentication and keyring together.
type IKEv2Profile struct {
	Name                string   `json:"name" req:"true" key:"true"`
	MatchIdentityRemote string   `json:"match_identity_remote" req:"true"`
	Authentication      *IKEAuth `json:"authentication,omitempty"`
	Keyring             string   `json:"keyring,omitempty"`
	Trustpoint          string   `json:"trustpoint,omitempty"`
	DPD                 *DPD     `json:"dpd,omitempty"`
}

// IKEAuth selects local and remote authentication methods.
type IKEAuth struct {
	Local  string `json:"local" req:"true" enum:"pre-share|rsa-sig|ecdsa-sig"`
	Remote string `json:"remote" req:"true" enum:"pre-share|rsa-sig|ecdsa-sig"`
}

// DPD is dead-peer detection.
type DPD struct {
	IntervalS int `json:"interval_s" req:"true"`
	RetryS    int `json:"retry_s" req:"true"`
}

// IPsec configuration.
type IPsec struct {
	TransformSets []TransformSet `json:"transform_sets,omitempty"`
	Profiles      []IPsecProfile `json:"profiles,omitempty"`
	CryptoMaps    []CryptoMap    `json:"crypto_maps,omitempty"`
}

// TransformSet is an IPsec transform set.
type TransformSet struct {
	Name string   `json:"name" req:"true" key:"true"`
	ESP  []string `json:"esp" req:"true"`
	Mode string   `json:"mode,omitempty" enum:"tunnel|transport"`
}

// IPsecProfile is used by VTI and DMVPN tunnels.
type IPsecProfile struct {
	Name          string   `json:"name" req:"true" key:"true"`
	TransformSets []string `json:"transform_sets" req:"true"`
	IKEv2Profile  string   `json:"ikev2_profile,omitempty"`
	PFS           string   `json:"pfs,omitempty"`
	LifetimeS     int      `json:"lifetime_s,omitempty"`
}

// CryptoMap is a policy-based (legacy) VPN entry.
type CryptoMap struct {
	Name          string   `json:"name" req:"true"`
	Seq           int      `json:"seq" req:"true"`
	Peer          string   `json:"peer" req:"true" fmt:"ip"`
	ACL           string   `json:"acl" req:"true"`
	TransformSets []string `json:"transform_sets" req:"true"`
	IKEv2Profile  string   `json:"ikev2_profile,omitempty"`
	Interface     string   `json:"interface" req:"true"`
}

// FlexVPN client or server settings.
type FlexVPN struct {
	Role            string   `json:"role" req:"true" enum:"client|server"`
	IKEv2Profile    string   `json:"ikev2_profile" req:"true"`
	Pool            string   `json:"pool,omitempty"`
	VirtualTemplate int      `json:"virtual_template,omitempty"`
	Peers           []string `json:"peers,omitempty" fmt:"ip"`
}

// NAT configuration.
type NAT struct {
	Pools   []NATPool    `json:"pools,omitempty"`
	Dynamic []DynamicNAT `json:"dynamic,omitempty"`
	Static  []StaticNAT  `json:"static,omitempty"`
}

// NATPool is a pool of global addresses.
type NATPool struct {
	Name         string `json:"name" req:"true" key:"true"`
	Start        string `json:"start" req:"true" fmt:"ipv4"`
	End          string `json:"end" req:"true" fmt:"ipv4"`
	PrefixLength int    `json:"prefix_length" req:"true"`
}

// DynamicNAT translates an ACL or route map to a pool or interface.
type DynamicNAT struct {
	ACL       string `json:"acl,omitempty"`
	RouteMap  string `json:"route_map,omitempty"`
	Pool      string `json:"pool,omitempty"`
	Interface string `json:"interface,omitempty"`
	Overload  bool   `json:"overload,omitempty"`
	VRF       string `json:"vrf,omitempty"`
}

// StaticNAT is a static translation.
type StaticNAT struct {
	InsideLocal  string `json:"inside_local" req:"true" fmt:"ipv4"`
	InsideGlobal string `json:"inside_global" req:"true" fmt:"ipv4"`
	Protocol     string `json:"protocol,omitempty" enum:"tcp|udp"`
	LocalPort    int    `json:"local_port,omitempty"`
	GlobalPort   int    `json:"global_port,omitempty"`
	VRF          string `json:"vrf,omitempty"`
}
