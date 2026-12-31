# Status, diagnostics and notifications

[All features](../FEATURES.md) · [Tiếng Việt](monitoring.vi.md)

**Menu:** Overview, Status, Diagnostics, System.

## Status
- **Overview:** WAN traffic, state of every connection, system information, what needs attention. Its blocks can be dragged into any order and resized; long text is shortened.
- Choose which blocks and ports the Overview shows.
- **What is on the disk** (Status, Monitoring): the size of each part, with a button to delete downloaded update packages.
- Traffic per device: one line per machine, IPv4 and IPv6 apart, with a search box.
- Interface status, gateways, service status (restart, stop, log), DHCP leases, open UPnP ports, traffic and monitoring graphs.
- **System Logs:** firewall (most blocked sources and ports, signs of port scans), system, PPP, wireless, DHCP, DNS, hardware faults. Filter, download, keep for a chosen time and size, send to a log server. The firewall log has a file of its own that spares the disk; how often it is written is a setting (5 seconds by default). Lines still in memory are lost at a power cut.
- **VPN:** who is connected over WireGuard, OpenVPN and IPsec, one tab each.

## Devices, sites and apps
- **Device map** (Status, Monitoring, Devices): who is using the line now, moving as they do; each device with its kind, name, speed, today's total and the past 31 days.
- A device that sends no name when it asks for an address (many TVs) is asked for one on the local network; the maker is read from the MAC address. You can set the name and kind yourself.
- **Sites and apps** (off until an administrator turns it on): the data and time each device spends on which sites and apps, and on which names and addresses. A site or app can be blocked for one device, for a time or at set hours. A warning tells of a device that sends unusually much. See [Operations](../OPERATIONS.md).

## Diagnostics
- Ping, traceroute, DNS lookup, port test.
- ARP/NDP, routes, connections, sockets, processes, running rules.
- Packet capture (pcap), disk health (S.M.A.R.T.), restart and shut down.
- Rule check: see [security](security.md).
- **Report a problem:** choose what fails; AiSense puts its log into one file, hiding public IP addresses, hardware addresses, e-mail and user names, to attach to an issue on GitHub.

## Notifications
System, General settings, Notifications: e-mail, Telegram or a webhook (Slack, Discord), for WAN down or back, stopped services, full disk or memory, blocked attackers, restarts and UPS. A bell on the page appears only for dangerous faults and serious attacks.

- **Status, VPN:** who is connected to WireGuard, OpenVPN and IPsec, connected people first, with a search box.
