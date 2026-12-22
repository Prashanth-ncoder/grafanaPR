package httpclient

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

const (
	defaultDialTimeout         = 30 * time.Second
	defaultTLSHandshakeTimeout = 10 * time.Second
	defaultIdleConnTimeout     = 90 * time.Second
	defaultMaxIdleConns        = 100
)

// Options configures the client and transport. A zero value for a field means
// "use the default"; negative values are rejected.
type Options struct {
	// Timeout is the overall request timeout of the http.Client. Zero means no timeout.
	// It has no effect on NewHTTPTransportWithOptions.
	Timeout time.Duration
	// DialTimeout limits connection establishment. Default 30s.
	DialTimeout time.Duration
	// TLSHandshakeTimeout limits the TLS handshake. Default 10s.
	TLSHandshakeTimeout time.Duration
	// IdleConnTimeout is how long an idle connection is kept. Default 90s.
	IdleConnTimeout time.Duration
	// MaxIdleConns is the maximum number of idle connections. Default 100.
	MaxIdleConns int
}

func (o Options) validate() error {
	for _, f := range []struct {
		name string
		neg  bool
	}{
		{"Timeout", o.Timeout < 0},
		{"DialTimeout", o.DialTimeout < 0},
		{"TLSHandshakeTimeout", o.TLSHandshakeTimeout < 0},
		{"IdleConnTimeout", o.IdleConnTimeout < 0},
		{"MaxIdleConns", o.MaxIdleConns < 0},
	} {
		if f.neg {
			return fmt.Errorf("httpclient: option %s must not be negative", f.name)
		}
	}
	return nil
}

// New creates a new http.Client.
func New() *http.Client {
	// Zero options are always valid.
	c, _ := NewWithOptions(Options{})
	return c
}

// NewWithOptions creates a new http.Client configured with the given options.
func NewWithOptions(opts Options) (*http.Client, error) {
	t, err := NewHTTPTransportWithOptions(opts)
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: t, Timeout: opts.Timeout}, nil
}

// NewHTTPTransport returns a new HTTP Transport, based off the definition in
// the stdlib http.DefaultTransport. It's not a clone, because that would return
// any mutations of http.DefaultTransport from other code at the time of the call.
// Any plugin that needs a default http transport should use this function.
func NewHTTPTransport() http.RoundTripper {
	// Zero options are always valid.
	t, _ := NewHTTPTransportWithOptions(Options{})
	return t
}

// NewHTTPTransportWithOptions is like NewHTTPTransport but applies the given options.
func NewHTTPTransportWithOptions(opts Options) (http.RoundTripper, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}
	maxIdle := opts.MaxIdleConns
	if maxIdle == 0 {
		maxIdle = defaultMaxIdleConns
	}
	dialer := &net.Dialer{
		Timeout:   orDefault(opts.DialTimeout, defaultDialTimeout),
		KeepAlive: 30 * time.Second,
	}
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          maxIdle,
		IdleConnTimeout:       orDefault(opts.IdleConnTimeout, defaultIdleConnTimeout),
		TLSHandshakeTimeout:   orDefault(opts.TLSHandshakeTimeout, defaultTLSHandshakeTimeout),
		ExpectContinueTimeout: 1 * time.Second,
	}, nil
}

func orDefault(v, def time.Duration) time.Duration {
	if v == 0 {
		return def
	}
	return v
}
