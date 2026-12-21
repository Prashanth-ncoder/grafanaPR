package retryer

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMaxRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		retryVal := 0

		err := Retry(func() (RetrySignal, error) {
			retryVal++
			return FuncFailure, nil
		}, 8, 100*time.Millisecond, 100*time.Millisecond)
		assert.Error(t, err) // Exceeding max-retries is an error.

		assert.Equal(t, 8, retryVal)
	})
}

func TestInvalidArgumentsDoNotCallBody(t *testing.T) {
	tests := []struct {
		name       string
		maxRetries int
		minDelay   time.Duration
		maxDelay   time.Duration
		wantErr    string
	}{
		{"zero maxRetries", 0, time.Millisecond, time.Second, "maxRetries must be greater than 0"},
		{"negative maxRetries", -1, time.Millisecond, time.Second, "maxRetries must be greater than 0"},
		{"minDelay greater than maxDelay", 3, time.Second, time.Millisecond, "minDelay"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := Retry(func() (RetrySignal, error) {
				calls++
				return FuncComplete, nil
			}, tt.maxRetries, tt.minDelay, tt.maxDelay)
			assert.ErrorContains(t, err, tt.wantErr)
			assert.Equal(t, 0, calls)
		})
	}
}

func TestEqualDelaysAreValid(t *testing.T) {
	calls := 0
	err := Retry(func() (RetrySignal, error) {
		calls++
		return FuncComplete, nil
	}, 1, time.Millisecond, time.Millisecond)
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
}
