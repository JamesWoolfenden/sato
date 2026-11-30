package cf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sato/src/ai"
)

// recordingConverter returns a canned result (or error) and records the request.
type recordingConverter struct {
	res   *ai.Result
	err   error
	calls []ai.Request
}

func (r *recordingConverter) Convert(_ context.Context, req ai.Request) (*ai.Result, error) {
	r.calls = append(r.calls, req)

	return r.res, r.err
}

func writeMeshTemplate(t *testing.T) (file, dest string) {
	t.Helper()

	dir := t.TempDir()
	file = filepath.Join(dir, "t.yaml")
	tmpl := "AWSTemplateFormatVersion: '2010-09-09'\nResources:\n  Thing:\n    Type: AWS::AppMesh::Mesh\n    Properties:\n      MeshName: bar\n"

	if err := os.WriteFile(file, []byte(tmpl), 0o600); err != nil {
		t.Fatal(err)
	}

	return file, filepath.Join(dir, "out")
}

func TestParse_aiFallbackSuccessWritesFile(t *testing.T) {
	// Not parallel: goformation is not thread-safe.
	file, dest := writeMeshTemplate(t)
	conv := &recordingConverter{res: &ai.Result{
		TFType:   "aws_appmesh_mesh",
		HCL:      "resource \"aws_appmesh_mesh\" \"thing\" {\n  name = \"canned\"\n}",
		Template: "resource \"aws_appmesh_mesh\" \"{{.item}}\" {}\n",
	}}

	if err := Parse(file, dest, WithAIFallback(conv)); err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(conv.calls) != 1 {
		t.Fatalf("converter called %d times, want 1", len(conv.calls))
	}

	req := conv.calls[0]
	if req.SourceType != "AWS::AppMesh::Mesh" || req.Name != "thing" || req.Provider != "aws" {
		t.Errorf("unexpected request: %+v", req)
	}

	got, err := os.ReadFile(filepath.Join(dest, "aws_appmesh_mesh.thing.tf"))
	if err != nil {
		t.Fatalf("generated file missing: %v", err)
	}

	if !strings.HasPrefix(string(got), ai.Header) || !strings.Contains(string(got), `name = "canned"`) {
		t.Errorf("unexpected generated content:\n%s", got)
	}

	draft, err := os.ReadFile(filepath.Join(dest, "_drafts", "aws_appmesh_mesh.template"))
	if err != nil || !strings.Contains(string(draft), "{{.item}}") {
		t.Errorf("draft not written correctly: %v %q", err, draft)
	}
}

// Pins current behaviour: a converter error is logged as a warning and Parse
// still returns nil, writing nothing for that resource.
func TestParse_aiFallbackErrorIsWarnedNotReturned(t *testing.T) {
	file, dest := writeMeshTemplate(t)
	conv := &recordingConverter{err: errors.New("boom")}

	if err := Parse(file, dest, WithAIFallback(conv)); err != nil {
		t.Fatalf("Parse returned %v, want nil (error is only warned)", err)
	}

	if len(conv.calls) != 1 {
		t.Fatalf("converter called %d times, want 1", len(conv.calls))
	}

	matches, _ := filepath.Glob(filepath.Join(dest, "aws_appmesh_mesh*"))
	if len(matches) != 0 {
		t.Errorf("unexpected output after converter error: %v", matches)
	}
}
