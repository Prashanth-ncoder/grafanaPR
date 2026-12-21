package util

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWithCancelWithReason(t *testing.T) {
	t.Run("should add custom reason to the standard error", func(t *testing.T) {
		expected := errors.New("test-err")
		ctx, fn := WithCancelCause(t.Context())
		fn(expected)
		select {
		case <-ctx.Done():
		default:
			require.Fail(t, "the context was not cancelled")
		}
		require.ErrorIs(t, ctx.Err(), expected)
		require.ErrorIs(t, ctx.Err(), context.Canceled)
	})

	t.Run("should return only the first reason if called multiple times", func(t *testing.T) {
		expected := errors.New("test-err")
		ctx, fn := WithCancelCause(t.Context())
		fn(expected)
		fn(errors.New("other error"))
		require.ErrorIs(t, ctx.Err(), expected)
	})

	t.Run("should return only the first reason if called multiple times", func(t *testing.T) {
		expected := errors.New("test-err")
		ctx, fn := WithCancelCause(t.Context())
		fn(expected)
		fn(errors.New("other error"))
		require.ErrorIs(t, ctx.Err(), expected)
	})

	t.Run("should return context.Canceled if no reason provided", func(t *testing.T) {
		ctx, fn := WithCancelCause(t.Context())
		fn(nil)
		require.Equal(t, ctx.Err(), context.Canceled)
	})
}

func TestWithCancelCauseReason(t *testing.T) {
	t.Run("CancelReason returns the reason and context.Cause matches", func(t *testing.T) {
		expected := errors.New("test-err")
		ctx, fn := WithCancelCause(t.Context())
		require.NoError(t, CancelReason(ctx))
		fn(expected)
		require.Equal(t, expected, CancelReason(ctx))
		require.Equal(t, expected, context.Cause(ctx))
		require.Equal(t, errors.Join(context.Canceled, expected), ctx.Err())
	})

	t.Run("CancelReason is nil for nil reason and foreign contexts", func(t *testing.T) {
		ctx, fn := WithCancelCause(t.Context())
		fn(nil)
		require.NoError(t, CancelReason(ctx))
		require.Equal(t, context.Canceled, ctx.Err())
		require.NoError(t, CancelReason(context.Background()))
	})

	t.Run("CancelReason is nil when the parent is cancelled", func(t *testing.T) {
		parent, cancelParent := context.WithCancelCause(t.Context())
		ctx, _ := WithCancelCause(parent)
		parentErr := errors.New("parent")
		cancelParent(parentErr)
		require.NoError(t, CancelReason(ctx))
		require.Equal(t, parentErr, context.Cause(ctx))
	})

	t.Run("only the first reason is kept", func(t *testing.T) {
		first := errors.New("first")
		ctx, fn := WithCancelCause(t.Context())
		fn(first)
		fn(errors.New("second"))
		require.Equal(t, first, CancelReason(ctx))
		require.Equal(t, first, context.Cause(ctx))
	})

	t.Run("concurrent cancels are safe and one reason wins", func(t *testing.T) {
		ctx, fn := WithCancelCause(t.Context())
		reasons := make([]error, 20)
		var wg sync.WaitGroup
		for i := range reasons {
			reasons[i] = fmt.Errorf("reason-%d", i)
			wg.Add(1)
			go func() {
				defer wg.Done()
				fn(reasons[i])
				_ = ctx.Err()
				_ = CancelReason(ctx)
			}()
		}
		wg.Wait()
		got := CancelReason(ctx)
		require.Contains(t, reasons, got)
		require.Equal(t, got, context.Cause(ctx))
		require.ErrorIs(t, ctx.Err(), got)
	})
}
