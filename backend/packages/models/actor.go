package models

import "context"

// Actor is the signed-in person, taken from the verified Casdoor token.
type Actor struct {
	Name   string
	Email  string
	Avatar string
	// IsAdmin is true for users who passed the admin group check.
	IsAdmin bool
	// BulkImport is true when a CRM marks the request as part of a bulk import.
	BulkImport bool
}

type actorKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

// ActorFrom returns the zero Actor when the request has no signed-in person.
func ActorFrom(ctx context.Context) Actor {
	actor, _ := ctx.Value(actorKey{}).(Actor)
	return actor
}

func ActorName(ctx context.Context) string { return ActorFrom(ctx).Name }
