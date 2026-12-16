package proxy

import "context"

type pathKey struct{}
type srcKey struct{}

func withTarget(ctx context.Context, path, src string) context.Context {
	return context.WithValue(context.WithValue(ctx, pathKey{}, path), srcKey{}, src)
}
