# Firewall rules, aliases and schedules

[All features](../FEATURES.md) · [Tiếng Việt](firewall-rules.vi.md)

**Menu:** Firewall: Rules, Alias, Schedules.

## Rules
- One tab per interface, checked from top to bottom; the first match decides. What no rule allows is blocked.
- **Floating** rules apply to several interfaces and are checked first.
- Action: allow, block (silently) or reject (answer at once). Direction in or out.
- IPv4, IPv6 or both; TCP, UDP, ICMP or any protocol; source and destination address, network or alias; ports.
- A gateway per rule, a schedule, a description, on or off, write to the log.
- Source and destination can be "everything but".
- Limits on connections: in all, per address, and new ones per minute (rules and port forwards).
- **No hidden doors:** the Rules and NAT pages also show what AiSense opens, blocks and redirects by itself (read only), each line naming the function that made it.

## Aliases
A name for a group of addresses, networks, domain names or ports. Changing the alias changes every rule that uses it. Names are looked up again every few minutes.

## Schedules
Days of the week and hours, past midnight too. A rule counts only at those times.

## Changing safely
Save puts the change in a draft. **Apply** tries it; if you do not press **Keep this configuration** in time (60 seconds, 180 when addresses change), the previous one returns. A restart returns it too.

## Advanced
System, General settings, Advanced: open connections, connection timeouts, static route filtering, TFTP proxy, Don't-Fragment, random IP ID, card offloading.
