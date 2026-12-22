package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultsMatchPreviousValues(t *testing.T) {
	for name, rt := range map[string]http.RoundTripper{
		"NewHTTPTransport": NewHTTPTransport(),
		"New":              New().Transport,
	} {
		t.Run(name, func(t *testing.T) {
			tr := rt.(*http.Transport)
			require.Equal(t, 100, tr.MaxIdleConns)
			require.Equal(t, 90*time.Second, tr.IdleConnTimeout)
			require.Equal(t, 10*time.Second, tr.TLSHandshakeTimeout)
			require.Equal(t, time.Second, tr.ExpectContinueTimeout)
			require.True(t, tr.ForceAttemptHTTP2)
		})
	}
	require.Zero(t, New().Timeout)
}

func TestOptionsApplied(t *testing.T) {
	opts := Options{
		Timeout:             5 * time.Second,
		DialTimeout:         2 * time.Second,
		TLSHandshakeTimeout: 3 * time.Second,
		IdleConnTimeout:     4 * time.Second,
		MaxIdleConns:        7,
	}
	c, err := NewWithOptions(opts)
	require.NoError(t, err)
	require.Equal(t, 5*time.Second, c.Timeout)
	tr := c.Transport.(*http.Transport)
	require.Equal(t, 3*time.Second, tr.TLSHandshakeTimeout)
	require.Equal(t, 4*time.Second, tr.IdleConnTimeout)
	require.Equal(t, 7, tr.MaxIdleConns)
	require.NotNil(t, tr.DialContext)

	rt, err := NewHTTPTransportWithOptions(opts)
	require.NoError(t, err)
	require.Equal(t, 7, rt.(*http.Transport).MaxIdleConns)
}

func TestDialTimeoutApplied(t *testing.T) {
	// A non-routable address makes the dial hang until the dial timeout fires.
	rt, err := NewHTTPTransportWithOptions(Options{DialTimeout: 50 * time.Millisecond})
	require.NoError(t, err)
	tr := rt.(*http.Transport)
	tr.Proxy = nil
	start := time.Now()
	conn, err := tr.DialContext(context.Background(), "tcp", "10.255.255.1:81")
	if err == nil {
		_ = conn.Close()
		t.Skip("network accepts connections to the non-routable address; cannot observe a dial timeout")
	}
	require.Less(t, time.Since(start), 5*time.Second)
}

func TestNegativeOptionsRejected(t *testing.T) {
	for name, o := range map[string]Options{
		"Timeout":             {Timeout: -1},
		"DialTimeout":         {DialTimeout: -1},
		"TLSHandshakeTimeout": {TLSHandshakeTimeout: -1},
		"IdleConnTimeout":     {IdleConnTimeout: -1},
		"MaxIdleConns":        {MaxIdleConns: -1},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewWithOptions(o)
			require.ErrorContains(t, err, name)
			_, err = NewHTTPTransportWithOptions(o)
			require.ErrorContains(t, err, name)
		})
	}
}

func TestTimeoutFiresAgainstSlowServer(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	c, err := NewWithOptions(Options{Timeout: 50 * time.Millisecond})
	require.NoError(t, err)
	resp, err := c.Get(srv.URL)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.Error(t, err)
	var ne interface{ Timeout() bool }
	require.ErrorAs(t, err, &ne)
	require.True(t, ne.Timeout())
}
