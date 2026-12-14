package httpx

import (
	"net"
	"net/http"
	"time"
)

// BaseClient returns a http client with reasonable defaults set.
func BaseClient() *http.Client {
	return &http.Client{
		Transport: BaseTransport(),
		Timeout:   10 * time.Second,
	}
}

// BaseTransport returns a http transport with reasonable defaults set.
func BaseTransport() *http.Transport {
	return &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}
