# High availability (two firewalls)

[README](../README.md) · [Tiếng Việt](HA.vi.md)

**Menu:** System, High availability. A backup firewall shares an address with the primary on each local network (and on a WAN with a static address). When the primary fails, the backup takes over within a few seconds, open connections included.

## Setting up
1. On both, add a card of its own for the link between them, with a static address (for example 10.255.255.1/30 and 10.255.255.2/30).
2. On both, turn high availability on: primary or backup, link, address of the other one and the same shared addresses. Then **pair** them: copy each machine's **Code of this machine** into **Code of the other machine** on the other. There is no shared password: each machine has its own key, and the two talk over TLS 1.3 on port 3781, on the link only.
3. On the primary, choose what it copies to the backup: rules, aliases, NAT, schedules, bandwidth, DHCP, DNS, users, VPN, block lists and attack protection, and other services. Change those parts on the primary. If they are changed on the backup (also while the primary is off), the primary stops copying and says so. The **direction of copying** is one way by default: nothing is taken from the backup, you can only overwrite it. Set to both ways, you may keep the backup's settings or **merge** them (new entries are added after you have seen them; each entry changed, removed or named the same is asked about). What is replaced is kept in History. Addresses, cards, name, admin and HA settings are never copied.

## Internet lost: HA switches to the backup WAN by itself
With a backup WAN, a pair moves to it **by itself** when the first line loses the Internet, also while its cable and signal are fine. The firewall in charge pings through each WAN and sends the traffic over the one that works; when the first line is back, it returns. The other firewall does not need to take over, since that would not change the line.

To have this: connect the backup line to both firewalls and set it up under System, Routing (gateways and gateway groups).

## Can somebody in between pose as the other firewall and push settings?
**No.** Settings, accounts, status and DHCP leases go over **TLS 1.3 with a key of each firewall**, checked in both directions. Each one believes only the key whose code you put in by hand, so somebody in between can neither read them nor send any.

Two other things on the link are not protected that way:

| What | Protection | What an intruder could do |
|---|---|---|
| Table of open connections (port 3780) | Not encrypted; taken only from the other firewall's address on the link | Listening on the link: see addresses and ports in use. Forging that address there: put false connections in the table |
| Claim of the shared addresses (VRRP, in the networks that share an address) | Not authenticated | From inside such a network: disturb which firewall holds the address |

Neither can change the settings.

### The link: a direct cable is recommended, a switch works too
The two firewalls can be linked **by a direct cable or through a switch**; both work. A direct cable is **recommended, not required**: then reading or changing the table of connections takes touching that cable or having already broken into one of the two firewalls, so its not being encrypted matters little. Through a switch, give the link a VLAN of its own on the switch, so that other machines are not on it.

The table holds addresses and ports only, no contents and no passwords. It is what lets calls and downloads go on when the other firewall takes over. pfSense copies it (pfsync) the same way, unencrypted, and also recommends a link of its own.

VRRP is spoken in your networks, not on the link, so how the two are linked does not change it: it relies on no hostile device being in those networks.

## Behaviour
- The pairing key belongs to each machine and is not in backups: after replacing or reinstalling one, copy its new code to the other (the same for sync between places).
- A pair set up before 0.22.5 has to be paired once after the update; until then no settings are copied.
- A firewall whose WAN card has no signal gives way to one that has it.
- Maintenance mode makes a firewall give way by hand.
- The primary can take over again when it is back, or leave the backup in charge.
- DHCP leases and site-to-site VPN follow the one in charge.

Not covered: shared IPv6 addresses. Use the same AiSense version on both.
