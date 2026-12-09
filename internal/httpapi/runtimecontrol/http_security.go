package runtimecontrol

import (
	"net/http"
	"strings"

	identityhttp "github.com/domainry/domainry-identity-sdk/httpmiddleware"
)

func uniqueBearer(request *http.Request) bool {
	values := request.Header.Values("Authorization")
	if len(values) != 1 || strings.Contains(values[0], ",") {
		return false
	}
	_, ok := identityhttp.BearerToken(request)
	return ok
}

func setSecurityHeaders(header http.Header) {
	header.Set("Cache-Control", "no-store")
	header.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	header.Set("Cross-Origin-Resource-Policy", "same-site")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
}

func appendVary(header http.Header, value string) {
	for _, current := range header.Values("Vary") {
		for _, entry := range strings.Split(current, ",") {
			if strings.EqualFold(strings.TrimSpace(entry), value) {
				return
			}
		}
	}
	header.Add("Vary", value)
}
