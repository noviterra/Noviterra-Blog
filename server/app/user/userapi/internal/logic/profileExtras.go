package logic

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	weatherTimeout         = 2 * time.Second
	locationTimeout        = 200 * time.Millisecond
	profileResponseReserve = 250 * time.Millisecond
)

// 为资料响应预留时间。即使缓存客户端未及时响应取消，也不继续等待附加信息。
func loadProfileExtra[T any](parent context.Context, limit time.Duration, load func(context.Context) (T, error)) (T, error) {
	var zero T
	if deadline, ok := parent.Deadline(); ok {
		limit = min(limit, time.Until(deadline)-profileResponseReserve)
	}
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return zero, err
	}

	type result struct {
		value T
		err   error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			if recover() != nil {
				r.err = status.Error(codes.Internal, "获取资料附加信息发生 panic")
			}
			done <- r
		}()
		r.value, r.err = load(ctx)
	}()
	select {
	case r := <-done:
		return r.value, r.err
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}
