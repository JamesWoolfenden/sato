package arm

import (
	"context"
	"testing"
	"time"

	"sato/src/ai"
)

type blockingConverter struct {
	started   chan struct{}
	cancelled chan struct{}
}

func (b *blockingConverter) Convert(ctx context.Context, _ ai.Request) (*ai.Result, error) {
	close(b.started)
	<-ctx.Done()
	close(b.cancelled)

	return nil, ctx.Err()
}

func TestParseResources_aiFallbackHonoursContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conv := &blockingConverter{started: make(chan struct{}), cancelled: make(chan struct{})}
	result := map[string]interface{}{
		"resources": []interface{}{
			map[string]interface{}{"type": "Microsoft.Made/up", "name": "mything", "resource": "mything"},
		},
	}
	done := make(chan struct{})

	go func() {
		defer close(done)

		_, _ = ParseResources(result, funcMap, t.TempDir(), WithAIFallback(conv), WithContext(ctx))
	}()

	select {
	case <-conv.started:
	case <-time.After(5 * time.Second):
		t.Fatal("converter was never called")
	}

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("ParseResources did not return after context cancellation")
	}

	select {
	case <-conv.cancelled:
	default:
		t.Fatal("converter did not observe cancellation")
	}
}
