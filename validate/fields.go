package validate

import (
	"fmt"
	"net/netip"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/gamethis/gleipnet/spec"
)

var (
	reHostname = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
	reVersion  = regexp.MustCompile(`^[0-9][0-9A-Za-z.()_-]*$`)
	reMACDot   = regexp.MustCompile(`^[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4}$`)
	reMACColon = regexp.MustCompile(`^([0-9A-Fa-f]{2}[:-]){5}[0-9A-Fa-f]{2}$`)
	reIfName   = regexp.MustCompile(`^[A-Za-z][A-Za-z-]*[0-9][0-9/.:]*$`)
	reSecret   = regexp.MustCompile(`^(env|file|vault|gsm)://.+`)
)

// UnresolvedSecretPrefix marks a secret the poller found on a device but
// could not turn into a reference.
const UnresolvedSecretPrefix = "capture://unresolved/" //nolint:gosec // a URI prefix, not a credential

// checkFields applies the struct-tag checks (fmt, key, secret) to a device.
func checkFields(c *Context, i int, emit emitter) {
	d := c.Devices[i]
	fw := &fieldWalker{emit: emit}
	fw.walk(reflect.ValueOf(d.Target), "target", nil)
	if d.Firmware != nil {
		fw.walk(reflect.ValueOf(*d.Firmware), "firmware", nil)
	}
	fw.walk(reflect.ValueOf(d.Intent), "intent", nil)
}

type fieldWalker struct {
	emit emitter
}

func (fw *fieldWalker) walk(v reflect.Value, path string, fi *spec.FieldInfo) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Pointer {
			fw.walk(v.Elem(), path, fi)
		}
	case reflect.Struct:
		if items := v.FieldByName("Items"); items.IsValid() && v.FieldByName("Managed").IsValid() {
			fw.walk(items, path, fi)
			return
		}
		for _, f := range spec.FieldsOf(v.Type()) {
			f := f
			fw.walk(v.Field(f.Index), path+"."+f.Name, &f)
		}
	case reflect.Slice:
		fw.duplicates(v, path)
		for j := 0; j < v.Len(); j++ {
			fw.walk(v.Index(j), fmt.Sprintf("%s[%d]", path, j), fi)
		}
	case reflect.Map:
		// maps only appear in metadata, which is not validated
	default:
		if fi != nil {
			fw.scalar(v, path, fi)
		}
	}
}

func (fw *fieldWalker) duplicates(v reflect.Value, path string) {
	et := v.Type().Elem()
	if et.Kind() != reflect.Struct {
		return
	}
	var keys []spec.FieldInfo
	for _, f := range spec.FieldsOf(et) {
		if f.Key {
			keys = append(keys, f)
		}
	}
	if len(keys) == 0 {
		return
	}
	seen := map[string]int{}
	for j := 0; j < v.Len(); j++ {
		parts := make([]string, len(keys))
		for k, f := range keys {
			parts[k] = fmt.Sprint(v.Index(j).Field(f.Index).Interface())
		}
		key := strings.Join(parts, "|")
		if first, ok := seen[key]; ok {
			fw.emit(CodeDuplicate, SeverityError, fmt.Sprintf("%s[%d]", path, j),
				"duplicate %s %q (first at %s[%d])", keys[0].Name, key, path, first)
			continue
		}
		seen[key] = j
	}
}

func (fw *fieldWalker) scalar(v reflect.Value, path string, fi *spec.FieldInfo) {
	if v.Kind() == reflect.String {
		s := v.String()
		if s == "" {
			return
		}
		if fi.Secret {
			switch {
			case strings.HasPrefix(s, UnresolvedSecretPrefix):
				fw.emit(CodeSecretUnresolved, SeverityError, path, "captured secret not replaced by a reference; store it and use env://, file://, vault:// or gsm://")
			case !reSecret.MatchString(s):
				fw.emit(CodeSecretLiteral, SeverityError, path, "secret must be a reference (env://, file://, vault://, gsm://), never a literal value")
			}
			return
		}
		if msg, code := checkFormat(fi.Format, s); msg != "" {
			fw.emit(code, SeverityError, path, "%s", msg)
		}
		return
	}
	if fi.Format == "vlan" && v.CanInt() && v.Int() != 0 {
		if n := v.Int(); n < 1 || n > 4094 {
			fw.emit(CodeVLAN, SeverityError, path, "VLAN %d out of range 1-4094", n)
		}
	}
}

// checkFormat returns a message and code when s does not match format.
func checkFormat(format, s string) (string, string) {
	switch format {
	case "ip":
		if _, err := netip.ParseAddr(s); err != nil {
			return fmt.Sprintf("%q is not an IP address", s), CodeAddress
		}
	case "ipv4":
		if a, err := netip.ParseAddr(s); err != nil || !a.Is4() {
			return fmt.Sprintf("%q is not an IPv4 address", s), CodeAddress
		}
	case "cidr":
		if _, err := netip.ParsePrefix(s); err != nil {
			return fmt.Sprintf("%q is not an address/prefix-length", s), CodeAddress
		}
	case "prefix":
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return fmt.Sprintf("%q is not a prefix", s), CodeAddress
		}
		if p.Masked() != p {
			return fmt.Sprintf("%q has host bits set; did you mean %s?", s, p.Masked()), CodeAddress
		}
	case "nexthop":
		if _, err := netip.ParseAddr(s); err != nil && !reIfName.MatchString(s) {
			return fmt.Sprintf("%q is neither an IP address nor an interface name", s), CodeAddress
		}
	case "hostname":
		if !reHostname.MatchString(s) {
			return fmt.Sprintf("%q is not a valid hostname (letters, digits, hyphens; max 63)", s), CodeFormat
		}
	case "version":
		if !reVersion.MatchString(s) {
			return fmt.Sprintf("%q is not a software version", s), CodeFormat
		}
	case "mac":
		if !reMACDot.MatchString(s) && !reMACColon.MatchString(s) {
			return fmt.Sprintf("%q is not a MAC address", s), CodeFormat
		}
	case "vlanlist":
		if _, err := ParseVLANList(s); err != nil {
			return err.Error(), CodeVLAN
		}
	}
	return "", ""
}

// ParseVLANList parses "10,20,30-40" into VLAN IDs.
func ParseVLANList(s string) ([]int, error) {
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		lo, hi, isRange := strings.Cut(part, "-")
		a, err := strconv.Atoi(lo)
		if err != nil {
			return nil, fmt.Errorf("%q is not a VLAN list", s)
		}
		b := a
		if isRange {
			if b, err = strconv.Atoi(hi); err != nil || b < a {
				return nil, fmt.Errorf("%q is not a VLAN list", s)
			}
		}
		if a < 1 || b > 4094 {
			return nil, fmt.Errorf("VLAN list %q has VLANs outside 1-4094", s)
		}
		for v := a; v <= b; v++ {
			out = append(out, v)
		}
	}
	return out, nil
}
