package arm

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sato/src/ai"
)

type recordingConverter struct {
	res   *ai.Result
	err   error
	calls []ai.Request
}

func (r *recordingConverter) Convert(_ context.Context, req ai.Request) (*ai.Result, error) {
	r.calls = append(r.calls, req)

	return r.res, r.err
}

func madeUpResources() map[string]interface{} {
	return map[string]interface{}{
		"resources": []interface{}{
			map[string]interface{}{"type": "Microsoft.Made/up", "name": "mything", "resource": "mything"},
		},
	}
}

func TestParseResources_aiFallbackSuccessContent(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	conv := &recordingConverter{res: &ai.Result{
		TFType:   "azurerm_made_up",
		HCL:      "resource \"azurerm_made_up\" \"mything\" {\n  name = \"canned\"\n}",
		Template: "resource \"azurerm_made_up\" \"{{.item}}\" {}\n",
	}}

	if _, err := ParseResources(madeUpResources(), funcMap, dest, WithAIFallback(conv)); err != nil {
		t.Fatalf("ParseResources: %v", err)
	}

	if len(conv.calls) != 1 {
		t.Fatalf("converter called %d times, want 1", len(conv.calls))
	}

	req := conv.calls[0]
	if req.SourceType != "Microsoft.Made/up" || req.Name != "mything" || req.Provider != "azurerm" {
		t.Errorf("unexpected request: %+v", req)
	}

	got, err := os.ReadFile(filepath.Join(dest, "azurerm_made_up.mything.tf"))
	if err != nil {
		t.Fatalf("generated file missing: %v", err)
	}

	if !strings.HasPrefix(string(got), ai.Header) || !strings.Contains(string(got), `name = "canned"`) {
		t.Errorf("unexpected generated content:\n%s", got)
	}
}

// Pins current behaviour: a converter error is warned, ParseResources returns
// nil and nothing is written.
func TestParseResources_aiFallbackErrorIsWarnedNotReturned(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	conv := &recordingConverter{err: errors.New("boom")}

	if _, err := ParseResources(madeUpResources(), funcMap, dest, WithAIFallback(conv)); err != nil {
		t.Fatalf("ParseResources returned %v, want nil", err)
	}

	if len(conv.calls) != 1 {
		t.Fatalf("converter called %d times, want 1", len(conv.calls))
	}

	matches, _ := filepath.Glob(filepath.Join(dest, "*.tf"))
	if len(matches) != 0 {
		t.Errorf("unexpected output after converter error: %v", matches)
	}
}
