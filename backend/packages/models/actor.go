package models

import "context"

type actorNameKey struct{}

func WithActorName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, actorNameKey{}, name)
}

func ActorName(ctx context.Context) string {
	name, _ := ctx.Value(actorNameKey{}).(string)
	return name
}
