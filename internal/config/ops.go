package config

import (
	"fmt"
	"slices"
	"strings"
)

// Operation is one change in a proposal. Plugins may use all but set_setting,
// which is for the assistant (see setting.go for what it may not touch).
type Operation struct {
	Op          string       `json:"op"`
	ID          string       `json:"id,omitempty"`
	Position    string       `json:"position,omitempty"` // top | bottom
	Enabled     *bool        `json:"enabled,omitempty"`
	Rule        *Rule        `json:"rule,omitempty"`
	Alias       *Alias       `json:"alias,omitempty"`
	PortForward *PortForward `json:"port_forward,omitempty"`
	// Of set_setting.
	Path    string   `json:"path,omitempty"`
	Value   string   `json:"value,omitempty"`   // JSON
	Secrets []string `json:"secrets,omitempty"` // fields the administrator types
}

// ApplyOps returns a modified, validated copy of c.
func (c *Config) ApplyOps(ops []Operation) (*Config, error) { return c.ApplyOpsWith(ops, nil) }

// ApplyOpsWith also fills in what the administrator typed: secrets[i] belongs
// to ops[i].
func (c *Config) ApplyOpsWith(ops []Operation, secrets []map[string]string) (*Config, error) {
	n := c.Clone()
	for i := range ops {
		var err error
		if ops[i].Op == "set_setting" {
			var typed map[string]string
			if i < len(secrets) {
				typed = secrets[i]
			}
			err = n.set(&ops[i], typed)
		} else {
			err = n.applyOp(&ops[i])
		}
		if err != nil {
			return nil, fmt.Errorf("operation %d (%s): %w", i+1, ops[i].Op, err)
		}
	}
	n.namedSchedules()
	n.PickNetworks()
	n.VPN.Complete()
	n.OpenVPN.Complete()
	n.IPsec.Complete()
	n.Normalize()
	return n, n.Validate()
}

// namedSchedules lets a rule name its schedule by the name: who proposes a new
// schedule and its rule together does not know the ID the schedule will get.
func (c *Config) namedSchedules() {
	for i := range c.Rules {
		want := c.Rules[i].Schedule
		if want == "" || slices.ContainsFunc(c.Schedules, func(s Schedule) bool { return s.ID == want }) {
			continue
		}
		if k := slices.IndexFunc(c.Schedules, func(s Schedule) bool { return strings.EqualFold(s.Name, want) }); k >= 0 {
			c.Rules[i].Schedule = c.Schedules[k].ID
		}
	}
}

func (c *Config) applyOp(o *Operation) error {
	ruleIdx := slices.IndexFunc(c.Rules, func(r Rule) bool { return r.ID == o.ID })
	fwdIdx := slices.IndexFunc(c.PortForwards, func(p PortForward) bool { return p.ID == o.ID })
	missing := fmt.Errorf("ID %q not found", o.ID)
	switch o.Op {
	case "add_rule":
		if o.Rule == nil {
			return fmt.Errorf("the rule field is missing")
		}
		// The ID is fixed at proposal time so that approval is reproducible.
		if o.Rule.ID == "" {
			o.Rule.ID = NewID()
		}
		if onTop(o.Position, o.Rule.Action) {
			c.Rules = slices.Insert(c.Rules, 0, *o.Rule)
		} else {
			c.Rules = append(c.Rules, *o.Rule)
		}
	case "delete_rule":
		if ruleIdx < 0 {
			return missing
		}
		c.Rules = slices.Delete(c.Rules, ruleIdx, ruleIdx+1)
	case "set_rule_enabled":
		if o.Enabled == nil {
			return fmt.Errorf("the enabled field is missing")
		}
		if ruleIdx < 0 {
			return missing
		}
		c.Rules[ruleIdx].Enabled = *o.Enabled
	case "set_alias":
		if o.Alias == nil {
			return fmt.Errorf("the alias field is missing")
		}
		if a := c.Alias(o.Alias.Name); a != nil {
			*a = *o.Alias
		} else {
			c.Aliases = append(c.Aliases, *o.Alias)
		}
	case "delete_alias":
		k := slices.IndexFunc(c.Aliases, func(a Alias) bool { return a.Name == o.ID })
		if k < 0 {
			return missing
		}
		c.Aliases = slices.Delete(c.Aliases, k, k+1)
	case "add_port_forward":
		if o.PortForward == nil {
			return fmt.Errorf("the port_forward field is missing")
		}
		if o.PortForward.ID == "" {
			o.PortForward.ID = NewID()
		}
		c.PortForwards = append(c.PortForwards, *o.PortForward)
	case "delete_port_forward":
		if fwdIdx < 0 {
			return missing
		}
		c.PortForwards = slices.Delete(c.PortForwards, fwdIdx, fwdIdx+1)
	default:
		return fmt.Errorf("unsupported operation")
	}
	return nil
}

// onTop says where a proposed rule goes. Rules are read from the top and the
// first that fits decides, so a block put last, behind "may go anywhere", would
// never count: it goes first unless the bottom is asked for.
func onTop(position, action string) bool {
	return position == "top" || position == "" && action != "pass"
}
