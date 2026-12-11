// Package reqinfo carries who-sent-this facts about a request (address, browser or
// app, request ID) from the HTTP layer to the database, where every audit entry
// records them (GAP G-066: complete audit fields). Kept apart so both httpx and db
// can use it without importing each other.
package reqinfo

import "context"

type key struct{}

// Info is what an audit entry records about the request that caused it.
type Info struct {
	IP        string // client address (the load balancer's, unless TrustProxy)
	UserAgent string // first 200 characters
	RequestID string // matches the API's log line for the request
}

func With(ctx context.Context, i Info) context.Context { return context.WithValue(ctx, key{}, i) }

func From(ctx context.Context) Info {
	i, _ := ctx.Value(key{}).(Info)
	return i
}
