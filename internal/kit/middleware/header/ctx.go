package header

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v2/transport"
)

// 注意: header 传递不区分大小写
func GetValuesFromContext(ctx context.Context, key string) string {
	if tr, ok := transport.FromServerContext(ctx); ok {
		for _, k := range tr.RequestHeader().Keys() {
			if strings.ToLower(k) == strings.ToLower(key) {
				return tr.RequestHeader().Get(k)
			}
		}
	}

	return ""
}

func SetValuesToContext(ctx context.Context, key string, value string) {
	if tr, ok := transport.FromServerContext(ctx); ok {
		tr.RequestHeader().Set(key, value)
	}
}
