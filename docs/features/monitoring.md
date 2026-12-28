# Status, diagnostics and notifications

[All features](../FEATURES.md) · [Tiếng Việt](monitoring.vi.md)

**Menu:** Overview, Status, Diagnostics, System.

## Status
- **Overview:** WAN traffic, state of every connection, system information, what needs attention.
- Interface status, gateways, service status (restart, stop, log), DHCP leases, open UPnP ports, traffic and monitoring graphs.
- **System Logs:** firewall (most blocked sources and ports, signs of port scans), system, PPP, wireless, DHCP, DNS, hardware faults. Filter, download, keep for a chosen time and size, send to a log server.

## Diagnostics
- Ping, traceroute, DNS lookup, port test.
- ARP/NDP, routes, connections, sockets, processes, running rules.
- Packet capture (pcap), disk health (S.M.A.R.T.), restart and shut down.
- Rule check: see [security](security.md).
- **Report a problem:** choose what fails; AiSense puts its log into one file, hiding public IP addresses, hardware addresses, e-mail and user names, to attach to an issue on GitHub.

## Notifications
System, General settings, Notifications: e-mail, Telegram or a webhook (Slack, Discord), for WAN down or back, stopped services, full disk or memory, blocked attackers, restarts and UPS. A bell on the page appears only for dangerous faults and serious attacks.
