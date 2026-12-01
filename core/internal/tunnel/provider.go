package tunnel

import "context"

// Provider abstracts how a locally hosted site is exposed to guests (SPEC §3.2).
type Provider interface {
	Name() string
	Start(ctx context.Context, localPort int) (baseURL string, err error)
	Stop() error
}
