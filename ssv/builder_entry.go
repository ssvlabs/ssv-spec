package ssv

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

// BuilderEntry is one cluster-configured direct-builder connection for the builder-request-auth extension
// (SIP #94 §5). Data is the token agreed with the builder out of band, signed byte-for-byte; AuthData says what
// is signed when none is set. Entries MUST be byte-identical across all operators, and SSV caps them at
// MaxBuilderEntries per validator.
type BuilderEntry struct {
	Data []byte
	URL  string
}

// MaxBuilderEntries is SSV's per-validator cap on configured builder entries, those sharing auth data included
// (SIP #94 §5): NewProposerPreferencesRunner rejects more. It is a sub-cap of the beacon-API's
// MAX_BUILDER_ENTRIES (64), and keeps an auth packet within the §7 limit of 8 entries.
const MaxBuilderEntries = 8

// AuthData returns the bytes signed for this entry (SIP #94 §5, builder-specs #168), or nil when there are
// none, in which case the auth round skips the entry:
//   - a configured Data is signed as is. A zero-length one is invalid, not a request for the default: nil.
//   - with no Data (nil), the default of the upstream get_default_auth_data rule: the URL's hostname in
//     lowercase ASCII, without scheme, userinfo, port, path, query or fragment, an IPv6 literal in RFC 5952
//     compressed hex-only form inside brackets. Nil when none can be derived: an internationalized hostname
//     must be supplied in punycode, and a zoned IPv6 literal is invalid.
func (e BuilderEntry) AuthData() []byte {
	if e.Data != nil {
		if len(e.Data) == 0 {
			return nil
		}
		return e.Data
	}
	return defaultAuthData(e.URL)
}

// defaultAuthData applies the upstream get_default_auth_data rule to a builder URL, returning nil when no
// ASCII hostname can be derived (an unparsable URL or a non-ASCII host).
func defaultAuthData(rawURL string) []byte {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	// url.Hostname drops userinfo and the port and unbrackets an IPv6 literal.
	host := u.Hostname()
	// U+0130 (İ) is the one code point where Go's strings.ToLower and Python's str.lower disagree on the
	// result's ASCII-ness: Go folds it to ASCII "i", but upstream's Python folds it to "i" + U+0307 (a
	// combining dot) and rejects the host via isascii(). Reject it before lowercasing so the derived auth
	// root can't diverge from upstream's (SIP #94 §5, builder-specs #168).
	if strings.ContainsRune(host, '\u0130') {
		return nil
	}
	host = strings.ToLower(host)
	if host == "" || !isASCII(host) {
		return nil
	}
	if strings.Contains(host, ":") { // IPv6 literal
		ip := net.ParseIP(host)
		if ip == nil {
			return nil
		}
		host = "[" + compressIPv6(ip) + "]"
	}
	return []byte(host)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 0x7f {
			return false
		}
	}
	return true
}

// compressIPv6 renders an IPv6 address in RFC 5952 form: lowercase hex groups with the longest run of zero
// groups collapsed to "::". Unlike net.IP.String it never uses the mixed IPv4 dotted notation, so
// ::ffff:192.0.2.1 renders as ::ffff:c000:201, matching get_default_auth_data.
func compressIPv6(ip net.IP) string {
	ip = ip.To16()
	if ip == nil {
		return ""
	}
	var groups [8]uint16
	for i := range groups {
		groups[i] = uint16(ip[2*i])<<8 | uint16(ip[2*i+1])
	}
	// Pick the longest run of zero groups (length >= 2) to collapse to "::".
	bestStart, bestLen := -1, 0
	for i := 0; i < 8; {
		if groups[i] != 0 {
			i++
			continue
		}
		j := i
		for j < 8 && groups[j] == 0 {
			j++
		}
		if j-i > bestLen {
			bestStart, bestLen = i, j-i
		}
		i = j
	}
	if bestLen < 2 {
		bestStart = -1
	}
	var b strings.Builder
	lastColon := false
	for i := 0; i < 8; i++ {
		if i == bestStart {
			b.WriteString("::")
			lastColon = true
			i += bestLen - 1
			continue
		}
		if b.Len() > 0 && !lastColon {
			b.WriteByte(':')
		}
		b.WriteString(strconv.FormatUint(uint64(groups[i]), 16))
		lastColon = false
	}
	return b.String()
}
