package main

import (
	"net/http"
	"net/netip"
	"strings"
)

// cloudflareRanges is the list at https://www.cloudflare.com/ips-v4 and /ips-v6.
// A range that Cloudflare adds and this list lacks gets 403 until it is added here.
var cloudflareRanges = prefixes(
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18",
	"108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17",
	"162.158.0.0/15", "104.16.0.0/13", "104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32",
	"2a06:98c0::/29", "2c0f:f248::/32",
)

func prefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, s := range list {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

// sender is the address that connected to our gateway: the gateway appends it to X-Forwarded-For,
// so only the last entry counts and every entry before it can be forged.
func sender(r *http.Request) (netip.Addr, bool) {
	lines := r.Header.Values("X-Forwarded-For")
	if len(lines) == 0 {
		return netip.Addr{}, false
	}
	entries := strings.Split(lines[len(lines)-1], ",")
	addr, err := netip.ParseAddr(strings.TrimSpace(entries[len(entries)-1]))
	return addr.Unmap(), err == nil
}

// onlyCloudflare refuses a request that went past Cloudflare. Without it a caller could forge CF-Connecting-IP.
// The health check comes from the node itself.
func onlyCloudflare(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			addr, ok := sender(r)
			if !ok || !contains(cloudflareRanges, addr) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func contains(ranges []netip.Prefix, addr netip.Addr) bool {
	for _, p := range ranges {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}
