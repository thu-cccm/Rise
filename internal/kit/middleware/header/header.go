package header

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"google.golang.org/grpc/metadata"
)

func HeaderToMetadata() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				keys := tr.RequestHeader().Keys()
				for _, key := range keys {
					if strings.HasPrefix(strings.ToLower(key), "x-") {
						ctx = metadata.AppendToOutgoingContext(ctx, key, tr.RequestHeader().Get(key))
					}
				}
			}

			return handler(ctx, req)
		}
	}
}
