package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/grafana/grafana/pkg/infra/log"
	contextmodel "github.com/grafana/grafana/pkg/services/contexthandler/model"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/grafana/grafana/pkg/web"
)

func TestValidateHostHeader(t *testing.T) {
	tests := []struct {
		name         string
		domain, host string
		path         string
		render       bool
		wantStatus   int
	}{
		{name: "matching host", domain: "localhost", host: "localhost", wantStatus: http.StatusOK},
		{name: "matching host with port", domain: "localhost", host: "localhost:3000", wantStatus: http.StatusOK},
		{name: "case insensitive", domain: "LocalHost", host: "localhost:3000", wantStatus: http.StatusOK},
		{name: "mismatch redirects", domain: "localhost", host: "example.com:3000", wantStatus: http.StatusMovedPermanently},
		{name: "IPv6 domain with bracketed host and port", domain: "::1", host: "[::1]:3000", wantStatus: http.StatusOK},
		{name: "IPv6 domain with bracketed host", domain: "::1", host: "[::1]", wantStatus: http.StatusOK},
		{name: "bracketed IPv6 domain", domain: "[::1]", host: "[::1]:3000", wantStatus: http.StatusOK},
		{name: "other IPv6 host redirects", domain: "::1", host: "[::2]:3000", wantStatus: http.StatusMovedPermanently},
		{name: "mismatch on bootdata", domain: "localhost", host: "example.com", path: "/bootdata", wantStatus: http.StatusNoContent},
		{name: "render call is ignored", domain: "localhost", host: "example.com", render: true, wantStatus: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := setting.NewCfg()
			cfg.Domain = tc.domain
			cfg.AppURL = "http://" + tc.domain + ":3000/"
			path := tc.path
			if path == "" {
				path = "/"
			}
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Host = tc.host
			rec := httptest.NewRecorder()
			c := &contextmodel.ReqContext{
				Context:      &web.Context{Req: req, Resp: web.NewResponseWriter(http.MethodGet, rec)},
				Logger:       log.NewNopLogger(),
				IsRenderCall: tc.render,
			}

			ValidateHostHeader(cfg).(func(*contextmodel.ReqContext))(c)

			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantStatus == http.StatusNoContent {
				require.Equal(t, tc.domain, rec.Header().Get("Redirect-Domain"))
			}
		})
	}
}
