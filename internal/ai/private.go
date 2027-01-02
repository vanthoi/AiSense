package ai

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"aisense/internal/config"
)

// Some of what the assistant can look up tells about the people on the network:
// which machines they are, how much they use, where they connected. It waits
// until the administrator allows it. A yes holds for the conversation, so that
// the question does not come again and again; related data is asked for
// together. A no holds for the question being answered.

// private names the part each of those tools belongs to.
var private = map[string]string{
	"get_devices": "machines", "get_traffic": "machines",
	"get_vpn": "connections", "query_logs": "connections", "summarize_logs": "connections",
}

// Ask is what waits for the administrator.
type Ask struct {
	ID   string `json:"id"`
	Part string `json:"part"` // machines | connections
	yes  chan bool
}

var answerWithin = 5 * time.Minute

const denied = "The administrator did not allow this to be sent. Answer without it, and say what could not be looked at. Do not ask for it again in this answer."

// allowed waits for the answer, unless it is known.
func (a *Assistant) allowed(ctx context.Context, part string) bool {
	a.mu.Lock()
	if a.granted[part] || a.refused[part] {
		yes := a.granted[part]
		a.mu.Unlock()
		return yes
	}
	q := &Ask{ID: config.NewID(), Part: part, yes: make(chan bool, 1)}
	a.ask, a.activity = q, "Waiting for your permission"
	a.mu.Unlock()
	yes := false
	select {
	case yes = <-q.yes:
	case <-ctx.Done():
	case <-time.After(answerWithin):
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ask, a.activity = nil, "Thinking"
	if a.granted == nil {
		a.granted = map[string]bool{}
	}
	if a.refused == nil {
		a.refused = map[string]bool{}
	}
	if yes {
		a.granted[part] = true
	} else {
		a.refused[part] = true
	}
	return yes
}

// Answer is what the administrator chose.
func (a *Assistant) Answer(id string, yes bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ask == nil || a.ask.ID != id {
		return errors.New("this question is no longer waiting")
	}
	select {
	case a.ask.yes <- yes:
	default: // answered already
	}
	return nil
}

// use1 does one tool call for the model.
func (a *Assistant) use1(ctx context.Context, name string, args []byte) (string, error) {
	a.setActivity(name)
	if part := private[name]; part != "" && !a.allowed(ctx, part) {
		return "", errors.New(denied)
	}
	a.setActivity(name)
	return a.call(name, args)
}

// looked answers the tools that the web server has the facts for.
func (a *Assistant) looked(name string) (string, error) {
	if a.Facts == nil {
		return "", errors.New("this cannot be looked up here")
	}
	v, err := a.Facts(name)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(v)
	return string(b), err
}
