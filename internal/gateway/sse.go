package gateway

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// The OpenAI Responses API terminates an SSE stream with a "response.completed"
// event and nothing else. LiteLLM's /v1/responses translator instead appends
// the chat-completions terminator "data: [DONE]", which is not valid JSON,
// and it omits the "event:" line that the Responses API always sends.
//
// Codex's Responses stream parser JSON-decodes every data payload, so it
// aborts the turn with "Failed to parse SSE event (Syntax)" when it reaches
// "[DONE]". The gateway normalises the stream so a Responses client sees the
// exact shape the OpenAI API produces.
//
// The chat-completions and messages streams are left untouched: there
// "data: [DONE]" is the correct terminator and clients expect it.

const doneTerminator = "[DONE]"

// sseEventType is the only field the gateway needs from an event payload.
type sseEventType struct {
	Type string `json:"type"`
}

// sseNormalizer rewrites an OpenAI Responses event stream into the exact
// shape the OpenAI API produces: every event carries an "event:" line naming
// its type, and the chat-completions "[DONE]" terminator is removed.
//
// Every other byte, including line endings and blank separators, is passed
// through unchanged.
type sseNormalizer struct {
	r       *bufio.Reader
	closer  io.Closer
	pending []byte
	err     error
}

func newSSENormalizer(r io.Reader) *sseNormalizer {
	return &sseNormalizer{r: bufio.NewReader(r)}
}

// Close closes the underlying response body.
func (f *sseNormalizer) Close() error {
	if f.closer != nil {
		return f.closer.Close()
	}
	return nil
}

func (f *sseNormalizer) Read(p []byte) (int, error) {
	for {
		if len(f.pending) > 0 {
			n := copy(p, f.pending)
			f.pending = f.pending[n:]
			return n, nil
		}
		if f.err != nil {
			return 0, f.err
		}
		line, err := f.r.ReadString('\n')
		if err != nil {
			f.err = err
		}
		if isDoneLine(line) {
			if f.err != nil {
				return 0, f.err
			}
			continue
		}
		if name, ok := eventName(line); ok {
			// The payload already names its type; emit the matching
			// "event:" line first so the stream matches the OpenAI API.
			f.pending = []byte("event: " + name + "\n" + line)
			continue
		}
		if len(line) == 0 {
			if f.err != nil {
				return 0, f.err
			}
			continue
		}
		f.pending = []byte(line)
	}
}

// isDoneLine reports whether the line is the chat-completions end-of-stream
// marker, with or without a trailing newline.
func isDoneLine(line string) bool {
	trimmed := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(trimmed, "data:") {
		return false
	}
	return strings.TrimSpace(strings.TrimPrefix(trimmed, "data:")) == doneTerminator
}

// eventName returns the Responses event type carried by a "data:" line. It
// reports false for any line that is not a JSON event payload.
func eventName(line string) (string, bool) {
	trimmed := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(trimmed, "data:") {
		return "", false
	}
	payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
	if payload == "" {
		return "", false
	}
	var ev sseEventType
	if err := json.Unmarshal([]byte(payload), &ev); err != nil || ev.Type == "" {
		return "", false
	}
	return ev.Type, true
}

// normalizeResponsesStream rewrites a Responses API event stream in place.
// It is a no-op for any response that is not a Responses event stream.
func normalizeResponsesStream(resp *http.Response) {
	if resp == nil || resp.Request == nil || resp.Request.URL == nil {
		return
	}
	if resp.Request.URL.Path != "/v1/responses" {
		return
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		return
	}
	norm := newSSENormalizer(resp.Body)
	norm.closer = resp.Body
	resp.Body = norm
	resp.ContentLength = -1
	resp.Header.Del("Content-Length")
}
