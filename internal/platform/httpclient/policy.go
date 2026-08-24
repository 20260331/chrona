package httpclient

import (
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"net"
	"net/url"
	"strings"
)

type Policy struct {
	AllowedHosts   []string
	AllowPrivate   bool
	AllowedSchemes []string
}

func DefaultPolicy() Policy { return Policy{AllowedSchemes: []string{"http", "https"}} }
func (p Policy) Validate(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	allowed := false
	for _, scheme := range p.AllowedSchemes {
		if u.Scheme == scheme {
			allowed = true
		}
	}
	if !allowed {
		return fmt.Errorf("scheme %q is not allowed", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("missing host")
	}
	if len(p.AllowedHosts) > 0 {
		matched := false
		for _, allowedHost := range p.AllowedHosts {
			if host == allowedHost || strings.HasSuffix(host, "."+allowedHost) {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("host %q is not allowlisted", host)
		}
	}
	if ip := net.ParseIP(host); ip != nil && !p.AllowPrivate && domain.IsPrivateAddress(host) && !ip.IsLoopback() {
		return fmt.Errorf("private destination not allowed")
	}
	return nil
}
