package requestmeta

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
)

type clientIPKey struct{}

func WithClientIP(r *http.Request, ip netip.Addr) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), clientIPKey{}, ip.Unmap()))
}

func ClientIP(r *http.Request) netip.Addr {
	if ip, ok := r.Context().Value(clientIPKey{}).(netip.Addr); ok {
		return ip
	}
	if peer, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		return peer.Addr().Unmap()
	}
	peer, _ := netip.ParseAddr(r.RemoteAddr)
	return peer.Unmap()
}

const maxTrustedProxyHops = 64

func ResolveClientIP(r *http.Request, trusted []netip.Prefix) (netip.Addr, error) {
	peer := ClientIP(r)
	if !peer.IsValid() {
		return netip.Addr{}, fmt.Errorf("invalid connection peer")
	}
	isTrusted := func(ip netip.Addr) bool {
		for _, prefix := range trusted {
			if prefix.Contains(ip) {
				return true
			}
		}
		return false
	}
	if !isTrusted(peer) {
		return peer, nil
	}
	forwarded := r.Header.Values("X-Forwarded-For")
	if len(forwarded) == 0 {
		return peer, nil
	}
	values := strings.Split(strings.Join(forwarded, ","), ",")
	current := peer
	hops := 0
	for i := len(values) - 1; i >= 0; i-- {
		if !isTrusted(current) {
			return current, nil
		}
		if hops >= maxTrustedProxyHops {
			return peer, nil
		}
		next, err := netip.ParseAddr(strings.TrimSpace(values[i]))
		if err != nil || next.Zone() != "" {
			return peer, nil
		}
		current = next.Unmap()
		hops++
	}
	return current, nil
}

func TrustedProxies(values []string) ([]netip.Prefix, error) {
	result := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			address, e := netip.ParseAddr(value)
			if e != nil || address.Zone() != "" {
				return nil, fmt.Errorf("invalid proxy %q", value)
			}
			address = address.Unmap()
			prefix = netip.PrefixFrom(address, address.BitLen())
		}
		if prefix.Addr().Is4In6() && prefix.Bits() >= 96 {
			prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
		}
		result = append(result, prefix.Masked())
	}
	return result, nil
}
