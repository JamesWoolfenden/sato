package arm

import (
	"context"

	"sato/src/ai"
)

type options struct {
	fallback ai.Converter
	ctx      context.Context
}

// Option configures Parse.
type Option func(*options)

// WithAIFallback enables LLM-backed conversion for resource types that have no
// hand-written template. The generated HCL is written with an AI header and a
// reusable draft template lands in <destination>/_drafts/.
func WithAIFallback(c ai.Converter) Option {
	return func(o *options) { o.fallback = c }
}

// WithContext sets the context passed to the AI fallback converter, so a
// caller can cancel an in-flight call. Defaults to context.Background().
func WithContext(ctx context.Context) Option {
	return func(o *options) { o.ctx = ctx }
}

func (o options) context() context.Context {
	if o.ctx == nil {
		return context.Background()
	}

	return o.ctx
}
