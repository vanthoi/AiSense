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

## Your rules and the automatic ones

You cannot edit the automatic rules, but your **block** rules usually come before them. Rules are read from the top; the first match decides.

|To block|Possible|How|
|---|---|---|
|LAN to a VLAN or another LAN|Yes|On the LAN tab add a Block rule to that network, **above** the rule that allows everything|
|One machine reaching one on **another network**|Yes|The same, with the two addresses as source and destination|
|Machines using the firewall's DNS or time|Yes|A Block rule on that interface|
|VPN users, or inside machines using an opened port (NAT reflection)|Yes, with **Floating**|A rule on an interface tab does not beat these automatic pass rules|
|LAN machines reaching the admin page and SSH|Yes|A rule on the LAN tab does not beat the anti-lockout rule. Use **Blocked machines** (DHCP Server), or from 0.22.5 the list **Only these addresses may administer** (General settings)|
|Two machines on the **same network** seeing each other|No|They talk through the switch or Wi-Fi, not through the firewall. Separate them by VLAN, or use port isolation on the switch and client isolation on the access point|

> A new block rule normally **does not cut open connections**. From 0.22.6, tick **Cut open connections** on a Block or Reject rule and they are ended when it is applied (matching the rule's source, destination, protocol and ports). Use it when a machine has been taken over. Connections to the firewall itself are not cut; where it cannot be told exactly (such as a MAC address as source) nothing is cut and the log says so. If a pass rule in front still allows the connection, the machine can open it again.

- **Rules that never match** (from 0.22.6): when a rule in front already matches everything a later one matches, the list says so under the later one: "Never applies" (different action) or "Not needed" (same action). Only what is certain from **one** rule is noted; several rules covering it together, or aliases containing each other, are not.

- **A source by MAC address** (from 0.22.5): in Source, pick the machine under "Machines by MAC address" or type its MAC (several with commas). The rule still catches it after it takes another IP, for example to keep one machine out of the accounting VLAN while it reaches the Internet. Only for machines directly on a LAN or VLAN of the firewall: behind a router or layer 3 switch only that device's MAC is seen, and a MAC can be faked. To shut a machine out quickly, use **Block** under Status › DHCP leases.
