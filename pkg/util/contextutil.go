package util

import (
	"context"
	"errors"
	"sync"
)

// this is a decorator for a regular context that contains a custom error and returns the
type contextWithCancellableReason struct {
	context.Context
	mtx sync.Mutex
	err error
}

func (c *contextWithCancellableReason) Err() error {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	if c.err != nil {
		return errors.Join(c.Context.Err(), c.err)
	}
	return c.Context.Err()
}

// CancelReason returns the reason passed to the cancel function of a context created by WithCancelCause.
// It returns nil if the context was not cancelled with a reason or is not of that type.
func CancelReason(ctx context.Context) error {
	c, ok := ctx.(*contextWithCancellableReason)
	if !ok {
		return nil
	}
	c.mtx.Lock()
	defer c.mtx.Unlock()
	return c.err
}

type CancelCauseFunc func(error)

// WithCancelCause creates a cancellable context that can be cancelled with a custom reason
func WithCancelCause(parent context.Context) (context.Context, CancelCauseFunc) {
	ctx, cancel := context.WithCancelCause(parent)
	errOnce := sync.Once{}
	result := &contextWithCancellableReason{
		Context: ctx,
	}
	cancelFn := func(reason error) {
		errOnce.Do(func() {
			result.mtx.Lock()
			result.err = reason
			result.mtx.Unlock()
			cancel(reason)
		})
	}
	return result, cancelFn
}
