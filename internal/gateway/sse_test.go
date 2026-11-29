package gateway

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestSSENormalizerRemovesDoneAndAddsEventNames(t *testing.T) {
	in := strings.Join([]string{
		`data: {"type":"response.created","id":"r1"}`,
		"",
		`data: {"type":"response.output_text.delta","delta":"hi"}`,
		"",
		`data: [DONE]`,
		"",
	}, "\n")

	out, err := io.ReadAll(newSSENormalizer(strings.NewReader(in)))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	got := string(out)

	if strings.Contains(got, doneTerminator) {
		t.Fatalf("terminator survived: %q", got)
	}
	if !strings.Contains(got, "event: response.created\n") {
		t.Fatalf("missing event name line: %q", got)
	}
	if !strings.Contains(got, "event: response.output_text.delta\n") {
		t.Fatalf("missing event name line: %q", got)
	}
	if !strings.Contains(got, `"delta":"hi"`) {
		t.Fatalf("payload lost: %q", got)
	}
}

func TestSSENormalizerKeepsNonJSONDataLines(t *testing.T) {
	in := "data: keep-me\n\n"
	out, err := io.ReadAll(newSSENormalizer(strings.NewReader(in)))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := string(out); got != in {
		t.Fatalf("got %q want %q", got, in)
	}
}

func TestSSENormalizerHandlesLongLine(t *testing.T) {
	payload := strings.Repeat("x", 200000)
	in := "data: {\"type\":\"response.output_text.delta\",\"delta\":\"" + payload + "\"}\n\ndata: [DONE]\n\n"
	out, err := io.ReadAll(newSSENormalizer(strings.NewReader(in)))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, payload) {
		t.Fatal("long payload truncated")
	}
	if strings.Contains(got, doneTerminator) {
		t.Fatal("terminator survived")
	}
}

func TestNormalizeResponsesStreamOnlyForResponsesPath(t *testing.T) {
	body := "data: [DONE]\n\n"

	for _, tc := range []struct {
		name        string
		path        string
		contentType string
		wantChanged bool
	}{
		{"responses stream", "/v1/responses", "text/event-stream", true},
		{"chat stream", "/v1/chat/completions", "text/event-stream", false},
		{"messages stream", "/v1/messages", "text/event-stream", false},
		{"responses json", "/v1/responses", "application/json", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse("http://127.0.0.1:3889" + tc.path)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			resp := &http.Response{
				Request: &http.Request{URL: u},
				Header:  http.Header{"Content-Type": []string{tc.contentType}},
				Body:    io.NopCloser(strings.NewReader(body)),
			}
			normalizeResponsesStream(resp)
			out, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			changed := string(out) != body
			if changed != tc.wantChanged {
				t.Fatalf("changed=%v want %v (out=%q)", changed, tc.wantChanged, string(out))
			}
		})
	}
}
