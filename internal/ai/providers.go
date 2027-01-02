package ai

// The assistant can run on the models of three companies. Claude is reached
// with Anthropic's library (ai.go); the other two over their HTTP interfaces.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	Claude = "claude"
	OpenAI = "openai"
	Gemini = "gemini"
)

type provider struct {
	name    string // as shown
	baseEnv string // for the tests, and for a proxy of one's own
	base    string
	prefer  []string // taken when the account has it and nothing was chosen
}

var providers = map[string]provider{
	Claude: {name: "Claude", prefer: []string{defaultModel}},
	OpenAI: {"ChatGPT", "AISENSE_OPENAI_URL", "https://api.openai.com/v1", []string{"gpt-6.2-sol", "gpt-6.1-sol", "gpt-6.3-astra"}},
	Gemini: {"Gemini", "AISENSE_GEMINI_URL", "https://generativelanguage.googleapis.com/v1beta/openai", []string{"gemini-3.8-flash"}},
}

var claudeModels = []string{defaultModel, "claude-sonnet-5-6"}

type apiError struct {
	who     string
	status  int
	message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("%s API returned error %d: %s", e.who, e.status, e.message)
}

var web = &http.Client{Timeout: 5 * time.Minute}

// call sends body, or asks with GET when there is none, and reads the answer
// into out.
func call(ctx context.Context, id, key, path string, body, out any) error {
	p := providers[id]
	base := p.base
	if v := os.Getenv(p.baseEnv); v != "" {
		base = v
	}
	method, data := http.MethodGet, []byte(nil)
	if body != nil {
		method = http.MethodPost
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		data = b
	}
	r, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	r.Header.Set("Authorization", "Bearer "+key)
	r.Header.Set("Content-Type", "application/json")
	res, err := web.Do(r)
	if err != nil {
		return fmt.Errorf("%s could not be reached: %w", p.name, err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return &apiError{p.name, res.StatusCode, errorText(b)}
	}
	return json.Unmarshal(b, out)
}

// errorText takes the message out of an error answer; Gemini sometimes puts it
// in a list.
func errorText(b []byte) string {
	type answer struct {
		Error struct{ Message string }
	}
	var one answer
	var list []answer
	if json.Unmarshal(b, &one) != nil && json.Unmarshal(b, &list) == nil && len(list) > 0 {
		one = list[0]
	}
	s := one.Error.Message
	if s == "" {
		s = string(b)
	}
	return s[:min(len(s), 300)]
}

// models lists what the account of the key can use for talking.
func models(ctx context.Context, id, key string) ([]string, error) {
	if id == Claude {
		return claudeModels, nil
	}
	var out struct{ Data []struct{ ID string } }
	if err := call(ctx, id, key, "/models", nil, &out); err != nil {
		return nil, err
	}
	want := map[string]string{OpenAI: "gpt-", Gemini: "gemini-"}[id]
	var l []string
	for _, m := range out.Data {
		name := strings.TrimPrefix(m.ID, "models/")
		if strings.HasPrefix(name, want) && !slices.ContainsFunc([]string{"audio", "image", "realtime", "tts", "transcribe", "embedding", "live", "search"},
			func(x string) bool { return strings.Contains(name, x) }) {
			l = append(l, name)
		}
	}
	slices.Sort(l)
	return l, nil
}

// openaiTurn uses the Responses API: the newest models call tools only there.
// Nothing is kept at OpenAI, so everything said is sent again each time.
func (a *Assistant) openaiTurn(ctx context.Context, key, model string, items []json.RawMessage, prompt string) ([]json.RawMessage, string, error) {
	items = append(items[:len(items):len(items)], raw(map[string]any{"role": "user", "content": prompt}))
	var tools []any
	for _, t := range toolList() {
		tools = append(tools, map[string]any{"type": "function", "name": t.name, "description": t.about, "parameters": t.schema(), "strict": false})
	}
	for step := 0; step < maxSteps; step++ {
		var out struct {
			Status string
			Output []json.RawMessage
		}
		err := call(ctx, OpenAI, key, "/responses", map[string]any{"model": model, "instructions": system, "input": items, "tools": tools,
			"store": false, "include": []string{"reasoning.encrypted_content"}, "max_output_tokens": 16000}, &out)
		if err != nil {
			return nil, "", err
		}
		if out.Status != "completed" {
			return nil, "", fmt.Errorf("the answer was cut short (%s); try again or start a new conversation", out.Status)
		}
		items = append(items, out.Output...)
		var text []string
		var results []json.RawMessage
		for _, o := range out.Output {
			var x struct {
				Type, Name, Arguments string
				CallID                string `json:"call_id"`
				Content               []struct{ Type, Text, Refusal string }
			}
			if err := json.Unmarshal(o, &x); err != nil {
				return nil, "", err
			}
			switch x.Type {
			case "function_call":
				results = append(results, raw(map[string]any{"type": "function_call_output", "call_id": x.CallID, "output": a.run(ctx, x.Name, x.Arguments)}))
			case "message":
				for _, c := range x.Content {
					if c.Type == "refusal" {
						return nil, "", errRefused
					}
					text = append(text, c.Text)
				}
			}
		}
		if len(results) == 0 {
			return items, strings.TrimSpace(strings.Join(text, "\n")), nil
		}
		items = append(items, results...)
	}
	return nil, "", errTooMany
}

// geminiTurn uses Gemini's chat completions. What the model answers goes back
// exactly as it came: it carries signatures that have to be returned.
func (a *Assistant) geminiTurn(ctx context.Context, key, model string, msgs []json.RawMessage, prompt string) ([]json.RawMessage, string, error) {
	msgs = append(msgs[:len(msgs):len(msgs)], raw(map[string]any{"role": "user", "content": prompt}))
	var tools []any
	for _, t := range toolList() {
		tools = append(tools, map[string]any{"type": "function", "function": map[string]any{"name": t.name, "description": t.about, "parameters": plainSchema(t.schema())}})
	}
	for step := 0; step < maxSteps; step++ {
		var out struct {
			Choices []struct {
				Message json.RawMessage
				Finish  string `json:"finish_reason"`
			}
		}
		err := call(ctx, Gemini, key, "/chat/completions", map[string]any{"model": model, "tools": tools,
			"messages": append([]json.RawMessage{raw(map[string]any{"role": "system", "content": system})}, msgs...)}, &out)
		if err != nil {
			return nil, "", err
		}
		if len(out.Choices) == 0 {
			return nil, "", errRefused
		}
		c := out.Choices[0]
		if c.Finish == "length" {
			return nil, "", errors.New("the answer was cut short (length); try again or start a new conversation")
		}
		if c.Finish == "content_filter" {
			return nil, "", errRefused
		}
		var m struct {
			Content string
			Calls   []struct {
				ID       string
				Function struct{ Name, Arguments string }
			} `json:"tool_calls"`
		}
		if err := json.Unmarshal(c.Message, &m); err != nil {
			return nil, "", err
		}
		msgs = append(msgs, c.Message)
		if len(m.Calls) == 0 {
			return msgs, strings.TrimSpace(m.Content), nil
		}
		for _, x := range m.Calls {
			msgs = append(msgs, raw(map[string]any{"role": "tool", "tool_call_id": x.ID, "content": a.run(ctx, x.Function.Name, x.Function.Arguments)}))
		}
	}
	return nil, "", errTooMany
}

func raw(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// run does one tool call; a failure is told to the model, so it can correct itself.
func (a *Assistant) run(ctx context.Context, name, args string) string {
	if args == "" {
		args = "{}"
	}
	out, err := a.use1(ctx, name, []byte(args))
	if err != nil {
		return "Error: " + err.Error()
	}
	return out
}

// plainSchema leaves out what Gemini's schema does not know.
func plainSchema(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := map[string]any{}
		for k, y := range x {
			if k != "additionalProperties" {
				m[k] = plainSchema(y)
			}
		}
		if r, ok := m["required"].([]string); ok && len(r) == 0 {
			delete(m, "required")
		}
		return m
	default:
		return v
	}
}
