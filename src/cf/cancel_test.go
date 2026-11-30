package cf

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sato/src/ai"
)

// blockingConverter blocks until its context is cancelled.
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

func TestParse_aiFallbackHonoursContext(t *testing.T) {
	// Not parallel: goformation is not thread-safe.
	dir := t.TempDir()
	file := filepath.Join(dir, "t.yaml")

	tmpl := "AWSTemplateFormatVersion: '2010-09-09'\nResources:\n  Thing:\n    Type: AWS::AppMesh::Mesh\n    Properties:\n      MeshName: bar\n"
	if err := os.WriteFile(file, []byte(tmpl), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conv := &blockingConverter{started: make(chan struct{}), cancelled: make(chan struct{})}
	done := make(chan error, 1)

	go func() {
		done <- Parse(file, filepath.Join(dir, "out"), WithAIFallback(conv), WithContext(ctx))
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
		t.Fatal("Parse did not return after context cancellation")
	}

	select {
	case <-conv.cancelled:
	default:
		t.Fatal("converter did not observe cancellation")
	}
}
