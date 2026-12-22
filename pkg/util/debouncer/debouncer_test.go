package debouncer

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"
)

func TestDebouncer(t *testing.T) {
	t.Run("should process values after min wait", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var processedMu sync.Mutex
			processedValues := make(map[string]int)

			group, err := NewGroup(DebouncerOpts[string]{
				BufferSize: 10,
				ProcessHandler: func(ctx context.Context, value string) error {
					processedMu.Lock()
					processedValues[value]++
					processedMu.Unlock()
					return nil
				},
				MinWait: 10 * time.Millisecond,
				MaxWait: 500 * time.Millisecond,
			})
			require.NoError(t, err)

			ctx := t.Context()

			group.Start(ctx)
			defer group.Stop()

			require.NoError(t, group.Add("key1"))
			require.NoError(t, group.Add("key2"))
			// Should be deduplicated.
			require.NoError(t, group.Add("key1"))

			// Let the group consume all three additions before measuring the debounce interval.
			synctest.Wait()

			// Expire MinWait and finish both handlers before checking deduplication.
			synctest.Sleep(10 * time.Millisecond)

			processedMu.Lock()
			defer processedMu.Unlock()
			require.Equal(t, map[string]int{"key1": 1, "key2": 1}, processedValues)
		})
	})

	t.Run("should process values after max wait", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			processed := make(map[string]int, 1)
			clockMock := clock.NewMock()

			group, err := NewGroup(DebouncerOpts[string]{
				BufferSize: 10,
				ProcessHandler: func(ctx context.Context, value string) error {
					processed[value]++
					return nil
				},
				MinWait: 50 * time.Millisecond,
				MaxWait: 500 * time.Millisecond,
				clock:   clockMock,
			})
			require.NoError(t, err)

			ctx := t.Context()

			group.Start(ctx)

			start := clockMock.Now()

			for range 25 {
				_ = group.Add("key1")
				clockMock.Add(time.Millisecond * 40)
				if processed["key1"] == 1 {
					break
				}
			}

			// Make sure that the execution happened after the maxTimeout of 500ms, but before the next MaxTimeout.
			require.WithinDuration(t, start.Add(time.Millisecond*500), clockMock.Now(), time.Millisecond*499)
		})
	})

	t.Run("should handle buffer full", func(t *testing.T) {
		group, err := NewGroup(DebouncerOpts[string]{
			BufferSize:     1,
			ProcessHandler: func(ctx context.Context, value string) error { return nil },
			MinWait:        10 * time.Millisecond,
			MaxWait:        100 * time.Millisecond,
		})
		require.NoError(t, err)

		require.NoError(t, group.Add("key1"))
		// Buffer should be full by now as we are not reading from it yet.
		require.ErrorIs(t, group.Add("key2"), ErrBufferFull)
	})

	t.Run("should track metrics", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var wg sync.WaitGroup

			group, err := NewGroup(DebouncerOpts[string]{
				BufferSize: 10,
				ProcessHandler: func(ctx context.Context, value string) error {
					wg.Done()
					return nil
				},
				MinWait: 10 * time.Millisecond,
				MaxWait: 100 * time.Millisecond,

				Name: "test",
			})
			require.NoError(t, err)

			ctx := t.Context()

			group.Start(ctx)

			wg.Add(1)
			require.NoError(t, group.Add("key1"))
			require.NoError(t, group.Add("key1"))

			wg.Wait()

			require.Equal(t, float64(2), testutil.ToFloat64(group.metrics.itemsAddedCounter))
			require.Equal(t, float64(1), testutil.ToFloat64(group.metrics.itemsProcessedCounter))
		})
	})

	t.Run("should handle errors", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var (
				wg          sync.WaitGroup
				errs        = make(chan error, 10)
				expectedErr = errors.New("test error")
			)

			group, err := NewGroup(DebouncerOpts[string]{
				BufferSize: 10,
				ProcessHandler: func(ctx context.Context, value string) error {
					wg.Done()
					return expectedErr
				},
				MinWait:      10 * time.Millisecond,
				MaxWait:      100 * time.Millisecond,
				Reg:          prometheus.NewPedanticRegistry(),
				Name:         "test_errors",
				ErrorHandler: func(_ string, err error) { errs <- err },
			})
			require.NoError(t, err)

			ctx := t.Context()

			group.Start(ctx)

			wg.Add(1)
			require.NoError(t, group.Add("key1"))

			wg.Wait()

			require.Equal(t, expectedErr, <-errs)

			// Stop waits for the processing goroutine, which increments the counter after the error handler returns.
			group.Stop()
			require.Equal(t, float64(1), testutil.ToFloat64(group.metrics.processingErrorsCounter))
		})
	})

	t.Run("should gracefully handle stops", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			// Create a channel to signal when processing is done.
			done := make(chan struct{})

			group, err := NewGroup(DebouncerOpts[string]{
				BufferSize: 10,
				ProcessHandler: func(ctx context.Context, item string) error {
					// Start a goroutine to wait for context cancellation.
					go func() {
						<-ctx.Done()
						close(done)
					}()
					return nil
				},
				MinWait: 50 * time.Millisecond,
				MaxWait: 500 * time.Millisecond,
			})
			require.NoError(t, err)

			// Start the group with a context
			ctx := t.Context()

			group.Start(ctx)

			// Send an item to trigger processing.
			require.NoError(t, group.Add("key-1"))

			// Give the group a moment to process the item.
			time.Sleep(100 * time.Millisecond)

			// Stop the group, which should cancel the context.
			group.Stop()

			// Wait for the done signal or timeout.
			select {
			case <-done:
				// Success - the group was stopped and the context was canceled
			case <-time.After(time.Second):
				t.Fatal("Timed out waiting for group to stop")
			}
		})
	})
}

func TestDebouncerMaxWaitFor(t *testing.T) {
	const (
		minWait   = 50 * time.Millisecond
		maxWait   = 500 * time.Millisecond
		tickEvery = 20 * time.Millisecond
	)

	// run keeps adding every key more often than minWait for 'duration' and returns
	// the time at which each key was first processed.
	run := func(t *testing.T, maxWaitFor func(string) time.Duration, duration time.Duration, keys ...string) map[string]time.Duration {
		processed := make(map[string]time.Duration)
		synctest.Test(t, func(t *testing.T) {
			var mu sync.Mutex
			start := time.Now()

			group, err := NewGroup(DebouncerOpts[string]{
				BufferSize: 10,
				ProcessHandler: func(_ context.Context, key string) error {
					mu.Lock()
					defer mu.Unlock()
					if _, ok := processed[key]; !ok {
						processed[key] = time.Since(start)
					}
					return nil
				},
				MinWait:    minWait,
				MaxWait:    maxWait,
				MaxWaitFor: maxWaitFor,
			})
			require.NoError(t, err)

			group.Start(t.Context())
			defer group.Stop()

			for time.Since(start) < duration {
				for _, k := range keys {
					require.NoError(t, group.Add(k))
				}
				synctest.Sleep(tickEvery)
			}
			synctest.Wait()
		})
		return processed
	}

	t.Run("key with a shorter max wait is flushed at its own deadline while events keep arriving", func(t *testing.T) {
		processed := run(t, func(key string) time.Duration {
			if key == "fast" {
				return 100 * time.Millisecond
			}
			return 0
		}, 700*time.Millisecond, "fast", "slow")

		require.Equal(t, 100*time.Millisecond, processed["fast"])
		require.Equal(t, maxWait, processed["slow"])
	})

	t.Run("zero or negative override uses the global max wait", func(t *testing.T) {
		processed := run(t, func(key string) time.Duration {
			if key == "zero" {
				return 0
			}
			return -time.Second
		}, 700*time.Millisecond, "zero", "negative")

		require.Equal(t, maxWait, processed["zero"])
		require.Equal(t, maxWait, processed["negative"])
	})

	t.Run("unset option keeps default behaviour", func(t *testing.T) {
		processed := run(t, nil, 700*time.Millisecond, "key1")

		require.Equal(t, maxWait, processed["key1"])
	})
}
