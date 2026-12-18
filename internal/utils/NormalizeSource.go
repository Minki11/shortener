package utils

import (
	"net/url"
	"strings"
)

func NormalizeSource(referer string) string {
	trimmer := strings.TrimSpace(referer)

	if trimmer == "" {
		return "direct"
	}

	u, err := url.Parse(trimmer)
	if err != nil || u.Host == "" {
		return "direct"
	}

	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")

	if host == "" {
		return "direct"
	}

	return host
}
