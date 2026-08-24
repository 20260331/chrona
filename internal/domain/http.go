package domain

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

func ValidateHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("url must be absolute http or https")
	}
	if u.User != nil {
		return fmt.Errorf("url user credentials are not allowed")
	}
	if strings.Contains(u.Host, "@") {
		return fmt.Errorf("invalid URL host")
	}
	return nil
}

func IsPrivateAddress(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

// HeaderAllowed reports whether a task payload may supply the named header
// itself. Transport-layer control fields — Host, Content-Length, Connection,
// and Transfer-Encoding — are owned by Chrona's HTTP client and must not be
// overridden by tasks: forging them can desynchronize the outbound request
// (e.g. request smuggling via a mismatched length). Header names are
// case-insensitive, so the comparison folds the input to lower case.
func HeaderAllowed(name string) bool {
	switch strings.ToLower(name) {
	case "host", "content-length", "connection", "transfer-encoding":
		return false
	default:
		return true
	}
}
