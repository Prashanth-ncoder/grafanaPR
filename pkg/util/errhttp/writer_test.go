package errhttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/endpoints/request"

	"github.com/grafana/grafana/pkg/apimachinery/errutil"
)

func TestWrite(t *testing.T) {
	// Error without k8s context
	recorder, returnedStatusCode := doError(t, t.Context())
	assert.Equal(t, http.StatusGatewayTimeout, recorder.Code)
	assert.Equal(t, http.StatusGatewayTimeout, returnedStatusCode)
	assert.JSONEq(t, `{"message": "Timeout", "messageId": "test.thisIsExpected", "statusCode": 504}`, recorder.Body.String())

	// Another request, but within the k8s framework
	recorder, returnedStatusCode = doError(t, request.WithRequestInfo(t.Context(), &request.RequestInfo{
		APIGroup: "TestGroup",
	}))
	assert.Equal(t, http.StatusGatewayTimeout, recorder.Code)
	assert.Equal(t, http.StatusGatewayTimeout, returnedStatusCode)
	assert.JSONEq(t, `{
		"status": "Failure",
		"reason": "Timeout",
		"metadata": {},
		"message": "Timeout",
		"details": { "uid": "test.thisIsExpected" },
		"code": 504
	  }`, recorder.Body.String())
}

func TestWriteAPIStatus(t *testing.T) {
	want := metav1.Status{
		Status:  metav1.StatusFailure,
		Code:    http.StatusTooManyRequests,
		Reason:  metav1.StatusReasonTooManyRequests,
		Message: "search is busy",
		Details: &metav1.StatusDetails{
			Name:              "dashboard",
			Group:             "dashboard.grafana.app",
			Kind:              "dashboards",
			UID:               "uid",
			RetryAfterSeconds: 12,
		},
	}
	statusErr := &apierrors.StatusError{ErrStatus: want}
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "direct",
			err:  statusErr,
		},
		{
			name: "wrapped",
			err:  fmt.Errorf("search: %w", statusErr),
		},
		{
			name: "multiply wrapped",
			err:  fmt.Errorf("handler: %w", fmt.Errorf("search: %w", statusErr)),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			code := Write(t.Context(), tc.err, recorder)

			require.Equal(t, http.StatusTooManyRequests, code)
			require.Equal(t, code, recorder.Code)
			require.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

			var got metav1.Status
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
			require.Equal(t, want, got)
		})
	}
}

func doError(t *testing.T, ctx context.Context) (*httptest.ResponseRecorder, int) {
	t.Helper()

	const msgID = "test.thisIsExpected"
	base := errutil.Timeout(msgID)
	var statusCode int
	handler := func(writer http.ResponseWriter, _ *http.Request) {
		statusCode = Write(ctx, base.Errorf("got expected error"), writer)
	}

	req := httptest.NewRequest("GET", "http://localhost:3000/fake", nil)
	recorder := httptest.NewRecorder()

	handler(recorder, req)
	return recorder, statusCode
}

func TestWriteStatusByError(t *testing.T) {
	gErr := errutil.Internal("test.internal").Errorf("boom")
	tests := []struct {
		name       string
		err        error
		opts       []func(ErrorOptions) ErrorOptions
		wantStatus int
		wantMsgID  string
	}{
		{name: "plain canceled", err: context.Canceled, wantStatus: 499, wantMsgID: "core.ClientClosedRequest"},
		{name: "wrapped canceled", err: fmt.Errorf("query: %w", context.Canceled), wantStatus: 499, wantMsgID: "core.ClientClosedRequest"},
		{name: "canceled with fallback", err: context.Canceled, opts: []func(ErrorOptions) ErrorOptions{func(o ErrorOptions) ErrorOptions {
			return WithFallback(o, errutil.Timeout("test.fallback").Errorf("fb"))
		}}, wantStatus: 499, wantMsgID: "core.ClientClosedRequest"},
		{name: "deadline exceeded", err: context.DeadlineExceeded, wantStatus: http.StatusInternalServerError, wantMsgID: "core.MalformedError"},
		{name: "other error", err: errors.New("x"), wantStatus: http.StatusInternalServerError, wantMsgID: "core.MalformedError"},
		{name: "errutil error", err: gErr, wantStatus: http.StatusInternalServerError, wantMsgID: "test.internal"},
		{name: "errutil error wrapping canceled", err: errutil.Timeout("test.timeout").Errorf("t: %w", context.Canceled), wantStatus: http.StatusGatewayTimeout, wantMsgID: "test.timeout"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			code := Write(t.Context(), tc.err, recorder, tc.opts...)
			require.Equal(t, tc.wantStatus, code)
			require.Equal(t, tc.wantStatus, recorder.Code)

			var body map[string]any
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
			require.Equal(t, tc.wantMsgID, body["messageId"])
			require.NotEmpty(t, body["message"])
			require.EqualValues(t, tc.wantStatus, body["statusCode"])
		})
	}
}
