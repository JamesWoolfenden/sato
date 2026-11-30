package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func messagesBody(text string) string {
	b, _ := json.Marshal(map[string]any{
		"id":            "msg_test",
		"type":          "message",
		"role":          "assistant",
		"model":         "claude-test",
		"content":       []map[string]any{{"type": "text", "text": text}},
		"stop_reason":   "end_turn",
		"stop_sequence": nil,
		"usage":         map[string]any{"input_tokens": 1, "output_tokens": 1},
	})

	return string(b)
}

// newTestClaude points the SDK (which reads ANTHROPIC_BASE_URL itself) at an
// httptest server, so no network or real key is involved.
func newTestClaude(t *testing.T, h http.HandlerFunc) *Claude {
	t.Helper()

	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	t.Setenv("ANTHROPIC_VERTEX_PROJECT_ID", "")
	t.Setenv("ANTHROPIC_API_KEY", "test")
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_MODEL", "claude-test")

	return NewClaude()
}

func TestClaude_Convert_parsesMessagesResponse(t *testing.T) {
	var gotBody string

	c := newTestClaude(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(messagesBody("===TFTYPE===\n```\naws_sqs_queue\n```\n===HCL===\n```hcl\nresource \"aws_sqs_queue\" \"q\" {}\n```\n===TEMPLATE===\nresource \"aws_sqs_queue\" \"{{.item}}\" {}\n")))
	})

	res, err := c.Convert(context.Background(), Request{SourceType: "AWS::SQS::Queue", Provider: "aws", Name: "q", Resource: map[string]any{"QueueName": "x"}})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	if res.TFType != "aws_sqs_queue" || res.HCL != `resource "aws_sqs_queue" "q" {}` || !strings.Contains(res.Template, "{{.item}}") {
		t.Errorf("unexpected result: %+v", res)
	}

	if !strings.Contains(gotBody, `"model":"claude-test"`) || !strings.Contains(gotBody, "AWS::SQS::Queue") {
		t.Errorf("request body missing model or prompt: %s", gotBody)
	}
}

func TestClaude_Convert_serverErrorReturnsError(t *testing.T) {
	c := newTestClaude(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"nope"}}`))
	})

	res, err := c.Convert(context.Background(), Request{SourceType: "AWS::SQS::Queue"})
	if err == nil || res != nil {
		t.Fatalf("want error, got res=%v err=%v", res, err)
	}

	if !strings.Contains(err.Error(), "anthropic:") {
		t.Errorf("error not wrapped: %v", err)
	}
}

func TestClaude_Convert_missingMarkersReturnsError(t *testing.T) {
	c := newTestClaude(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(messagesBody("sorry, no sections here")))
	})

	if res, err := c.Convert(context.Background(), Request{SourceType: "X"}); err == nil || res != nil {
		t.Fatalf("want error, got res=%v err=%v", res, err)
	}
}
