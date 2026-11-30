package arm

import (
	"context"
	"errors"
	"testing"

	"sato/src/ai"
)

type cancelOnFirstConverter struct {
	cancel context.CancelFunc
	err    error
	calls  int
}

func (c *cancelOnFirstConverter) Convert(ctx context.Context, _ ai.Request) (*ai.Result, error) {
	c.calls++

	if c.cancel != nil {
		c.cancel()

		return nil, ctx.Err()
	}

	return nil, c.err
}

func threeMadeUp() map[string]interface{} {
	items := []interface{}{}
	for _, n := range []string{"one", "two", "three"} {
		items = append(items, map[string]interface{}{"type": "Microsoft.Made/up", "name": n, "resource": n})
	}

	return map[string]interface{}{"resources": items}
}

func TestParseResources_cancelStopsRemainingResources(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conv := &cancelOnFirstConverter{cancel: cancel}

	_, err := ParseResources(threeMadeUp(), funcMap, t.TempDir(), WithAIFallback(conv), WithContext(ctx))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}

	if conv.calls != 1 {
		t.Fatalf("converter called %d times, want 1", conv.calls)
	}
}

func TestParseResources_converterErrorDoesNotStopOthers(t *testing.T) {
	t.Parallel()

	conv := &cancelOnFirstConverter{err: errors.New("model said no")}

	if _, err := ParseResources(threeMadeUp(), funcMap, t.TempDir(), WithAIFallback(conv), WithContext(context.Background())); err != nil {
		t.Fatalf("err = %v", err)
	}

	if conv.calls != 3 {
		t.Fatalf("converter called %d times, want 3", conv.calls)
	}
}
