package metadata

import (
	"context"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// Option is metadata option.
type Option func(*options)

type options struct{}

// Server returns a new metadata middleware for server.
func Server(opts ...Option) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				header := tr.RequestHeader()
				md := metadata.Metadata{}
				for _, k := range header.Keys() {
					md[k] = header.Get(k)
				}
				ctx = metadata.NewServerContext(ctx, md)
			}
			return handler(ctx, req)
		}
	}
}

// Client returns a new metadata middleware for client.
func Client(opts ...Option) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if tr, ok := transport.FromClientContext(ctx); ok {
				header := tr.RequestHeader()
				if md, ok := metadata.FromClientContext(ctx); ok {
					for k, v := range md {
						header.Set(k, v)
					}
				}
			}
			return handler(ctx, req)
		}
	}
}
