package engine

import "errors"

// Power restarts or shuts down the machine.
func (e *Engine) Power(action string) error {
	if action != "reboot" && action != "poweroff" {
		return errors.New("there is no such action")
	}
	return e.run("", "systemctl", "--no-block", action)
}
