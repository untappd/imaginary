package main

import (
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Check the resolved address at socket creation so DNS cannot change the
// destination between validation and connection.
var publicImageTransport = func() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil || !publicImageIP(net.ParseIP(host)) {
			return ErrInvalidImageURL
		}
		return nil
	}}
	t.DialContext = dialer.DialContext
	return t
}()

var reservedImageNetworks = func() []*net.IPNet {
	var networks []*net.IPNet
	for _, block := range []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "172.16.0.0/12", "192.168.0.0/16", "198.18.0.0/15", "240.0.0.0/4", "fc00::/7", "fec0::/10", "64:ff9b::/96", "64:ff9b:1::/48", "2002::/16"} {
		_, network, _ := net.ParseCIDR(block)
		networks = append(networks, network)
	}
	return networks
}()

func publicImageIP(ip net.IP) bool {
	if !ip.IsGlobalUnicast() {
		return false
	}
	for _, network := range reservedImageNetworks {
		if network.Contains(ip) {
			return false
		}
	}
	return true
}

var numericImageHost = regexp.MustCompile(`(?i)^(0x[0-9a-f]+|[0-9]+)(\.(0x[0-9a-f]+|[0-9]+))*$`)

// RoundTrip also runs for redirects and for the optional size preflight.
type imageOrigins []*url.URL

func (origins imageOrigins) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL
	if u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || shouldRestrictOrigin(u, origins) {
		return nil, ErrInvalidImageURL
	}
	host := strings.TrimSuffix(u.Hostname(), ".")
	ip := net.ParseIP(host)
	if numericImageHost.MatchString(host) && (ip == nil || ip.String() != host) {
		return nil, ErrInvalidImageURL
	}
	if ip != nil && !publicImageIP(ip) {
		// An operator may explicitly configure an internal IP origin.
		for _, origin := range origins {
			if origin.Host == u.Host && origin.Scheme == u.Scheme && strings.HasPrefix(u.Path, origin.Path) {
				return http.DefaultTransport.RoundTrip(req)
			}
		}
		return nil, ErrInvalidImageURL
	}
	return publicImageTransport.RoundTrip(req)
}
