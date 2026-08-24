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
		return fmt.Errorf("url must not contain user information")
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

func HeaderAllowed(name string) bool {
	blocked := map[string]bool{"host": true, "content-length": true, "connection": true, "transfer-encoding": true}
	return !blocked[strings.ToLower(strings.TrimSpace(name))]
}
