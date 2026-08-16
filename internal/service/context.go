package service

import "context"

func detached(ctx context.Context) context.Context {
	return context.Background()
}
