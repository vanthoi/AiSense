# High availability (two firewalls)

[README](../README.md) · [Tiếng Việt](HA.vi.md)

**Menu:** System, High availability. A backup firewall shares an address with the primary on each local network (and on a WAN with a static address). When the primary fails, the backup takes over within a few seconds, open connections included.

## Setting up
1. On both, add a card of its own for the link between them, with a static address (for example 10.255.255.1/30 and 10.255.255.2/30).
2. On both, turn high availability on: primary or backup, link, address of the other one, the same shared password (10 characters or more) and the same shared addresses.
3. On the primary, choose what it copies to the backup: rules, aliases, NAT, schedules, bandwidth, DHCP, DNS, users, VPN, block lists and attack protection, and other services. Change those parts on the primary only. Addresses, cards, name, admin and HA settings are never copied.

## Behaviour
- A firewall whose WAN card has no signal gives way to one that has it.
- Maintenance mode makes a firewall give way by hand.
- The primary can take over again when it is back, or leave the backup in charge.
- DHCP leases and site-to-site VPN follow the one in charge.

Not covered: shared IPv6 addresses, and a WAN that has a signal but no Internet. Use the same AiSense version on both.
