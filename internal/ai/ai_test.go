package ai

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/netlog"
	"aisense/internal/nic"
)

const block = `{"op":"add_rule","position":"top","rule":{"enabled":true,"interface":"lan","action":"block","proto":"any","src":"any","src_port":"","dst":"%s","dst_port":"","log":true,"description":"x"}}`

// newAssistant talks to a fake API that replays the given responses.
func newAssistant(t *testing.T, replies ...string) (*Assistant, *engine.Engine, *[]string) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		w.Header().Set("Content-Type", "application/json")
		if len(bodies) > len(replies) {
			w.WriteHeader(400)
			io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"unexpected call"}}`)
			return
		}
		io.WriteString(w, replies[len(bodies)-1])
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_API_KEY", "test")
	d := t.TempDir()
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "pppoe", PPPoE: config.PPPoE{User: "ISPUSER", Password: "PPPSECRET"}},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.Admin.PasswordHash = "SECRETHASH"
	b, _ := json.Marshal(c)
	p := engine.Paths{Config: filepath.Join(d, "c.json"), State: d, Dnsmasq: filepath.Join(d, "d"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	os.WriteFile(p.Config, b, 0o600)
	e, err := engine.New(p, func(string, string, ...string) error { return nil }, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(e, &netlog.Store{}, filepath.Join(d, "ai.json")), e, &bodies
}

func reply(stop, content string) string {
	return `{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-6","stop_reason":"` + stop + `","stop_sequence":null,"usage":{"input_tokens":1,"output_tokens":1},"content":[` + content + `]}`
}

func tool(id, name, input string) string {
	return `{"type":"tool_use","id":"` + id + `","name":"` + name + `","input":` + input + `}`
}

func text(s string) string { return `{"type":"text","text":"` + s + `"}` }

func send(t *testing.T, a *Assistant, s string) View {
	t.Helper()
	if err := a.Send(s); err != nil {
		t.Fatal(err)
	}
	for range 1000 {
		if v := a.View(); !v.Busy {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timeout")
	return View{}
}

func proposal(dst string) string {
	return `{"title":"T","explanation":"E","operations":[` + strings.Replace(block, "%s", dst, 1) + `]}`
}

func TestProposalNeedsApproval(t *testing.T) {
	a, e, bodies := newAssistant(t,
		reply("tool_use", tool("t1", "get_config", "{}")+","+tool("t2", "propose_changes", proposal("not-an-ip"))),
		reply("tool_use", tool("t3", "propose_changes", proposal("203.0.113.9"))),
		reply("end_turn", text("xong")),
		reply("end_turn", text("ok")))
	v := send(t, a, "block 203.0.113.9")
	if n := len(v.Messages); n != 2 || v.Messages[1] != (Message{"assistant", "xong"}) {
		t.Fatalf("%+v", v.Messages)
	}
	if len(v.Proposals) != 1 || v.Proposals[0].Status != "open" {
		t.Fatalf("%+v", v.Proposals)
	}
	if e.Snapshot().Dirty {
		t.Fatal("proposal changed the draft without approval")
	}
	second := (*bodies)[1]
	if !strings.Contains(second, `"is_error":true`) || !strings.Contains(second, "not-an-ip") {
		t.Error("the invalid proposal was not reported back")
	}
	if strings.Contains(strings.Join(*bodies, ""), "SECRETHASH") || strings.Contains(strings.Join(*bodies, ""), "PPPSECRET") || strings.Contains(strings.Join(*bodies, ""), "ISPUSER") {
		t.Error("a secret was sent to the API")
	}
	if err := a.Decide(v.Proposals[0].ID, true); err != nil {
		t.Fatal(err)
	}
	s := e.Snapshot()
	if live, _ := e.Live(); !s.Dirty || s.Draft.Rules[0].Dst != "203.0.113.9" || len(live.Rules) != 1 {
		t.Fatal("approval must change the draft only")
	}
	if err := a.Decide(v.Proposals[0].ID, true); err == nil {
		t.Error("approved twice")
	}
	send(t, a, "thanks")
	if !strings.Contains((*bodies)[3], "approved proposal") {
		t.Error("the model was not told about the approval")
	}
}

func TestFailedTurnIsDropped(t *testing.T) {
	a, _, bodies := newAssistant(t,
		reply("max_tokens", tool("t1", "propose_changes", proposal("203.0.113.9"))),
		reply("end_turn", text("ok")))
	if v := send(t, a, "one"); v.Messages[1].Role != "error" || len(v.Proposals) != 0 {
		t.Fatalf("a truncated tool call was run: %+v", v)
	}
	send(t, a, "hai")
	if strings.Contains((*bodies)[1], "tool_use") {
		t.Error("the failed turn is still in the history")
	}
}

// A card that nothing uses yet is in the machine all the same.
func TestAssistantSeesFreeCards(t *testing.T) {
	a, e, _ := newAssistant(t)
	e.Cards = func() ([]nic.Card, error) {
		return []nic.Card{{Name: "lan0", MAC: "00:0c:29:00:00:02"}, {Name: "ens40", MAC: "00:0c:29:00:00:09"}}, nil
	}
	for _, ask := range [][2]string{{"get_config", "{}"}, {"get_settings", `{"section":"vlans"}`}} {
		if out, err := a.call(ask[0], []byte(ask[1])); err != nil || !strings.Contains(out, "00:0c:29:00:00:09") {
			t.Error(ask[0], err, out)
		}
	}
}

// A setting that is no rule, with a password the admin types: the model sees
// neither the old passwords nor the new one.
func TestSettingWithTypedPassword(t *testing.T) {
	op := `{"op":"set_setting","path":"ddns/-","value":"{\"provider\":\"noip\",\"interface\":\"wan\",\"host\":\"a.example.com\",\"user\":\"u\"}","secrets":["password"]}`
	a, e, bodies := newAssistant(t,
		reply("tool_use", tool("t1", "get_settings", `{"section":"interfaces"}`)+","+tool("t2", "propose_changes", `{"title":"T","explanation":"E","operations":[`+op+`]}`)),
		reply("end_turn", text("ok")))
	v := send(t, a, "add dynamic DNS")
	if len(v.Proposals) != 1 {
		t.Fatalf("%+v %s", v.Proposals, (*bodies)[len(*bodies)-1])
	}
	p := v.Proposals[0]
	if len(p.Needs) != 1 || len(p.Changes) != 1 || e.Snapshot().Dirty { // nothing but the new entry
		t.Fatalf("%+v", p)
	}
	if strings.Contains(strings.Join(*bodies, ""), "PPPSECRET") {
		t.Error("a secret was sent to the API")
	}
	if a.Decide(p.ID, true) == nil {
		t.Fatal("taken without the password")
	}
	if err := a.Decide(p.ID, true, map[string]string{"password": "typed-1234"}); err != nil {
		t.Fatal(err)
	}
	if d := e.Snapshot().Draft.DDNS; len(d) != 1 || !e.Snapshot().Dirty {
		t.Fatal(d)
	}
}
