package client

import (
	"net/http"
)

// UserAgentTransport is an http.RoundTripper that adds a User-Agent header to all requests.
type UserAgentTransport struct {
	Base      http.RoundTripper
	UserAgent string
}

// RoundTrip implements the http.RoundTripper interface.
func (t *UserAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone the request to avoid mutating the original
	r := req.Clone(req.Context())
	r.Header.Set("User-Agent", t.UserAgent)
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r)
}

// NewHTTPClientWithUserAgent creates an HTTP client that sets the given User-Agent header on all requests.
func NewHTTPClientWithUserAgent(userAgent string) *http.Client {
	return &http.Client{
		Transport: &UserAgentTransport{
			Base:      http.DefaultTransport,
			UserAgent: userAgent,
		},
	}
}
