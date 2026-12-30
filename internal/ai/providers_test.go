package ai

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"aisense/internal/secret"
)

// fake replays the answers of one provider and keeps what was sent.
func fake(t *testing.T, env string, replies ...string) *[]string {
	secret.Use(bytes.Repeat([]byte{1}, 32))
	t.Cleanup(func() { secret.Use(nil) })
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(401)
			io.WriteString(w, `[{"error":{"message":"bad key"}}]`)
			return
		}
		if r.URL.Path == "/models" {
			io.WriteString(w, `{"data":[{"id":"gpt-6.2-sol"},{"id":"gpt-6-luna"},{"id":"gpt-image-2"},{"id":"models/gemini-3.8-flash"},{"id":"models/gemini-embedding-2"}]}`)
			return
		}
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		if len(bodies) > len(replies) {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":{"message":"unexpected call"}}`)
			return
		}
		io.WriteString(w, replies[len(bodies)-1])
	}))
	t.Cleanup(srv.Close)
	t.Setenv(env, srv.URL)
	return &bodies
}

func TestOtherProviders(t *testing.T) {
	for _, x := range []struct {
		id, env, model string
		replies        []string
		kept           string // that must go back as it came
	}{
		{OpenAI, "AISENSE_OPENAI_URL", "gpt-6.2-sol", []string{
			`{"status":"completed","output":[{"type":"reasoning","encrypted_content":"SEALED"},{"type":"function_call","call_id":"c1","name":"get_config","arguments":"{}"}]}`,
			`{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"xong"}]}]}`}, "SEALED"},
		{Gemini, "AISENSE_GEMINI_URL", "gemini-3.8-flash", []string{
			`{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"c1","type":"function","extra_content":{"google":{"thought_signature":"SIGNED"}},"function":{"name":"get_config","arguments":"{}"}}]}}]}`,
			`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"xong"}}]}`}, "SIGNED"},
	} {
		t.Run(x.id, func(t *testing.T) {
			a, _, _ := newAssistant(t)
			bodies := fake(t, x.env, x.replies...)
			if err := a.Configure(x.id, "test-key"); err != nil {
				t.Fatal(err)
			}
			if v := a.View(); v.Provider != x.id || v.Model != x.model || !v.HasKey {
				t.Fatalf("%+v", v)
			}
			if p, keys, _ := New(a.eng, a.logs, a.keyFile).Keys(); p != x.id || keys[x.id] != "test-key" {
				t.Error("not kept:", p, keys)
			}
			if b, _ := os.ReadFile(a.keyFile); strings.Contains(string(b), "test-key") {
				t.Error("the key is readable on disk")
			}
			v := send(t, a, "hello")
			if len(v.Messages) != 2 || v.Messages[1] != (Message{"assistant", "xong"}) {
				t.Fatalf("%+v", v.Messages)
			}
			second := (*bodies)[1]
			if !strings.Contains(second, x.kept) || !strings.Contains(second, "lan0") {
				t.Error("the answer of the model or the result of the tool did not go back:", second)
			}
			for _, secret := range []string{"SECRETHASH", "PPPSECRET", "ISPUSER"} {
				if strings.Contains(strings.Join(*bodies, ""), secret) {
					t.Error("a secret was sent:", secret)
				}
			}
			if l, err := a.Models(); err != nil || len(l) == 0 || strings.Contains(strings.Join(l, " "), "embedding") || strings.Contains(strings.Join(l, " "), "image") {
				t.Error(l, err)
			}
		})
	}
}

func TestChangingProviderStartsAfresh(t *testing.T) {
	a, _, _ := newAssistant(t, reply("end_turn", text("ok")))
	send(t, a, "one")
	fake(t, "AISENSE_OPENAI_URL")
	if err := a.Configure(OpenAI, "test-key"); err != nil {
		t.Fatal(err)
	}
	if v := a.View(); len(v.Messages) != 0 || !v.Keys[OpenAI] {
		t.Fatalf("%+v", v)
	}
	if err := a.Configure("other", ""); err == nil {
		t.Error("an unknown provider was taken")
	}
}
