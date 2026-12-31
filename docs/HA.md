# High availability (two firewalls)

[README](../README.md) · [Tiếng Việt](HA.vi.md)

**Menu:** System, High availability. A backup firewall shares an address with the primary on each local network (and on a WAN with a static address). When the primary fails, the backup takes over within a few seconds, open connections included.

## Setting up
1. On both, add a card of its own for the link between them, with a static address (for example 10.255.255.1/30 and 10.255.255.2/30).
2. On both, turn high availability on: primary or backup, link, address of the other one and the same shared addresses. Then **pair** them: copy each machine's **Code of this machine** into **Code of the other machine** on the other. There is no shared password: each machine has its own key, and the two talk over TLS 1.3 on port 3781, on the link only.
3. On the primary, choose what it copies to the backup: rules, aliases, NAT, schedules, bandwidth, DHCP, DNS, users, VPN, block lists and attack protection, and other services. Change those parts on the primary. If they are changed on the backup (also while the primary is off), the primary stops copying and says so. The **direction of copying** is one way by default: nothing is taken from the backup, you can only overwrite it. Set to both ways, you may keep the backup's settings or **merge** them (new entries are added after you have seen them; each entry changed, removed or named the same is asked about). What is replaced is kept in History. Addresses, cards, name, admin and HA settings are never copied.

## Behaviour
- The pairing key belongs to each machine and is not in backups: after replacing or reinstalling one, copy its new code to the other (the same for sync between places).
- A pair set up before 0.22.5 has to be paired once after the update; until then no settings are copied.
- A firewall whose WAN card has no signal gives way to one that has it.
- Maintenance mode makes a firewall give way by hand.
- The primary can take over again when it is back, or leave the backup in charge.
- DHCP leases and site-to-site VPN follow the one in charge.

Not covered: shared IPv6 addresses, and a WAN that has a signal but no Internet. Use the same AiSense version on both.
