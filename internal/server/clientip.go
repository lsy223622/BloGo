package server

import (
	"net/http"
	"net/netip"

	"github.com/lsy223622/BloGo/internal/requestmeta"
)

func ClientIP(r *http.Request, trusted []netip.Prefix) (netip.Addr, error) {
	return requestmeta.ResolveClientIP(r, trusted)
}

func TrustedProxies(values []string) ([]netip.Prefix, error) {
	return requestmeta.TrustedProxies(values)
}
