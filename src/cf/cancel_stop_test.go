package cf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"sato/src/ai"
)

// cancelOnFirstConverter cancels the context on its first call and returns the context error.
type cancelOnFirstConverter struct {
	cancel context.CancelFunc
	calls  int
}

func (c *cancelOnFirstConverter) Convert(ctx context.Context, _ ai.Request) (*ai.Result, error) {
	c.calls++
	c.cancel()

	return nil, ctx.Err()
}

func writeMultiMeshTemplate(t *testing.T) (file, dest string) {
	t.Helper()

	dir := t.TempDir()
	file = filepath.Join(dir, "t.yaml")
	tmpl := "AWSTemplateFormatVersion: '2010-09-09'\nResources:\n"
	for _, n := range []string{"One", "Two", "Three"} {
		tmpl += "  " + n + ":\n    Type: AWS::AppMesh::Mesh\n    Properties:\n      MeshName: bar\n"
	}

	if err := os.WriteFile(file, []byte(tmpl), 0o600); err != nil {
		t.Fatal(err)
	}

	return file, filepath.Join(dir, "out")
}

func TestParse_cancelStopsRemainingResources(t *testing.T) {
	// Not parallel: goformation is not thread-safe.
	file, dest := writeMultiMeshTemplate(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conv := &cancelOnFirstConverter{cancel: cancel}

	err := Parse(file, dest, WithAIFallback(conv), WithContext(ctx))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Parse err = %v, want context.Canceled", err)
	}

	if conv.calls != 1 {
		t.Fatalf("converter called %d times, want 1", conv.calls)
	}
}

func TestParse_converterErrorDoesNotStopOthers(t *testing.T) {
	file, dest := writeMultiMeshTemplate(t)
	conv := &recordingConverter{err: errors.New("model said no")}

	if err := Parse(file, dest, WithAIFallback(conv), WithContext(context.Background())); err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(conv.calls) != 3 {
		t.Fatalf("converter called %d times, want 3", len(conv.calls))
	}
}
