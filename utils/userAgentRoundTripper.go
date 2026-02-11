package utils

import "net/http"

// UserAgentRoundTripper helps to ingest a custom User-Agent to the oauth2 library
type UserAgentRoundTripper struct {
	Next http.RoundTripper
}

func (u *UserAgentRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {

	req.Header.Set("User-Agent", UserAgent)

	// call the next rounttrip
	transport := u.Next
	if transport == nil {
		transport = GetTransport()
	}

	if transport == nil {
		transport = http.DefaultTransport
	}

	response, err := transport.RoundTrip(req)

	return response, err
}
