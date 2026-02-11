package utils

import (
	"crypto/tls"
	"net/http"
	"net/url"
)

// GetTransport returns an http.RoundTripper configured with the global Proxy settings.
// If a proxy is configured, it automatically skips TLS validation.
func GetTransport() http.RoundTripper {
	var transport http.RoundTripper

	if Proxy != "" {
		proxyURL, err := url.Parse(Proxy)
		if err == nil {
			transport = &http.Transport{
				Proxy:           http.ProxyURL(proxyURL),
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			}
		}
	}

	return transport
}
