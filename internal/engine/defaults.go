package engine

import "aisense/internal/config"

// Defaults puts rules and services of the draft back to those of a new
// installation. The network cards, the way in (admin page, SSH, VPN) and the
// Wi-Fi stay, so that nobody is locked out; nothing counts until Apply.
func (e *Engine) Defaults() error {
	e.mu.Lock()
	cur, rev := e.draft.Clone(), e.rev
	e.mu.Unlock()
	n := config.Default(cur.Interfaces)
	n.Hostname, n.Admin, n.Web, n.VLANs, n.Bridges, n.Cards = cur.Hostname, cur.Admin, cur.Web, cur.VLANs, cur.Bridges, cur.Cards
	n.Laggs, n.Tunnels = cur.Laggs, cur.Tunnels
	n.Wireless, n.SSH, n.VPN, n.Time.Zone = cur.Wireless, cur.SSH, cur.VPN, cur.Time.Zone
	n.Notify, n.OpenVPN, n.OpenVPNClients = cur.Notify, cur.OpenVPN, cur.OpenVPNClients
	n.HA = cur.HA
	n.Offbox, n.AuthServers = cur.Offbox, cur.AuthServers // the portal is off again
	n.IPsec, n.Logs, n.MaxStates, n.Advanced, n.UpdateSource = cur.IPsec, cur.Logs, cur.MaxStates, cur.Advanced, cur.UpdateSource
	n.PluginCatalog = cur.PluginCatalog
	n.UPS = cur.UPS
	n.ACME = cur.ACME
	return e.SetDraft(n, rev)
}
