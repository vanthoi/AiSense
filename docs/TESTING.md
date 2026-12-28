# How AiSense is tested

[Tiếng Việt](TESTING.vi.md)

This page records what was tested, how, what passed and what has **not** been tested. AiSense is young: it has been tested in virtual machines and network namespaces, not yet in long daily use on real hardware. Keep a way back to your old firewall.

## Test levels

| Level | What it does | How to run |
|---|---|---|
| Unit tests | Settings, rule generation, protocols, web API, access control (about 210 test functions; a few need a real RADIUS or LDAP server) | `make test` |
| Network tests | Real packets through real nftables, dnsmasq, WireGuard, OpenVPN and strongSwan in throwaway network namespaces, without root | `make e2e` |
| Web page tests | A headless browser drives the pages, on a desktop and a phone size | local scripts, not published |
| Virtual machines | Ubuntu 26.04 in VMware, including a pair of firewalls | by hand and by script |

The network tests cover: the basic firewall, attack protection, WireGuard, IPv6, several WANs (also with identical router addresses), site-to-site, WAN flapping and undo, recovery after a broken system update, block lists, UPnP, IGMP, OpenVPN, IPsec, NAT, advanced settings, per-device traffic, Let's Encrypt, captive portal and PPPoE server.

## Test round of 27 December 2026 (version 0.22.1, not yet released)

Environment: Ubuntu 26.04.1 LTS, kernel 7.0, two VMware virtual machines with 4 network cards each.

**Automated:** unit tests, all 20 network tests and the web page tests for interface assignments, several WANs, general pages, VPN, IPv6, block lists and high availability passed.

### High availability (two machines)

| Test | Result |
|---|---|
| The primary copies its settings to the secondary; addresses, name and HA settings of the secondary stay | Passed |
| The machine in charge dies: the other one takes over the shared address | Passed, about 3 seconds |
| The WAN card of the machine in charge loses its signal | Passed, about 8 seconds |
| Maintenance mode on and off | Passed |
| "Take back over" (preempt) | Passed |
| DHCP leases follow the machine in charge | Passed (lease file copied) |
| Installing the two packages HA needs from the web API | Passed |
| Restarting AiSense does not move the shared address | Passed |
| Requests to the pair's own addresses from a third machine | Refused |

### Faults

| Test | Result |
|---|---|
| Power cut (hard reset of the virtual machine), five times, also while copied settings were being saved | Passed: the machines came back, no configuration was damaged |
| Disk completely full on the secondary, then settings change, restart and power cut | Passed: the old settings stayed, the error was reported, services came back, and after space was freed the settings were copied without help |
| Upgrade from 0.22.0 to 0.22.1 with `install.sh` | Passed: settings kept, plugins that needed the new version started again |
| Port scan of the WAN address of both machines from outside | No open port among the common ones tried |
| 24 hours of continuous running, HA pair (no heavy load) | Passed: no AiSense service restarted, roles did not change, open files stayed steady, no new errors logged. Memory of the main service on the master grew from 145 to 173 MB, the backup stayed near 160 MB||

### Faults found and fixed in this round

- With a cable straight between the two machines, the secondary would not have taken over when the primary was off, because the link between them was being watched. It no longer is.
- Restarting AiSense also restarted keepalived, which moved the shared address to the other machine and back for no reason.

### Known small problems

- With a full disk the same error is logged every 15 seconds.
- The overview shows how full the disk is but does not warn when it is nearly full.

## Security checks

| Check | Result |
|---|---|
| By default only administration from inside is accepted; nothing is open on WAN | Passed (rules and port scan) |
| Saved rules cannot be loaded at start-up | By design everything is blocked except administration from inside (unit test) |
| Changing rules never leaves a gap: the new table replaces the old one in one step | By design |
| A request from another web site cannot change settings; the session cookie is HttpOnly, Secure and SameSite=Strict | Passed |
| Repeated wrong passwords get the address blocked (web and SSH) | Passed |
| 298 text settings filled with text that tries to break out of a line or quotes: none reaches a generated file that way | Passed (automated test) |
| A plugin package with a path leading outside, or with a link, is refused | Passed (unit test) |
| A plugin over its memory limit is stopped instead of swapping | Passed |

## Test round of 28 December 2026 (virtual machines, 0.22.1)

| Test | Result |
|---|---|
| Restarting the primary with a simulated call, a steady download and many new connections running | Passed after fixing connections breaking when the primary took over again: no packet lost, the download went on |
| Cutting the primary's power and switching it on again, same load | Passed: 2.8 to 3.2 s pause, 1.5% of call packets lost, 1 new connection failed, the download went on |
| Entering and leaving maintenance mode under load | Passed: no packet lost |
| Shared address on a WAN with a static IP | Passed |
| Update from the web page, good version | Passed |
| Update from the web page, deliberately broken version | Passed: went back by itself, the page says why, the log holds the error |
| A really full disk (95%) | Passed: old logs and downloaded packages removed, logs in use untouched, warning at the bell while still full |
| Updating Ubuntu from the web page and from the installer | Passed |

## Not tested yet

- A real PPPoE connection moving to the other machine (covered by a unit test only).
- VPN tunnels to other sites on a pair (covered by a unit test only).
- Long daily use on real hardware.

## Not supported in high availability

- Shared IPv6 addresses.
- Plugins and their settings are not copied to the secondary, and they also run on the machine standing by.
- A WAN that has a signal but no Internet does not cause a change-over.

## Known security limits

- High availability uses VRRP, which has no real authentication: a hostile device in the same network as a shared address could make both firewalls give it up. Connection states on the link between the two machines are not encrypted. Use a direct cable for that link, and do not share it.
- A plugin with full rights can do anything on the firewall. AiSense does not review plugin code.
- The ntopng plugin starts with the password `admin`; sign in and change it right after installing.

## Reporting a problem

Open an issue on GitHub and attach the log from Status > System Logs > AiSense (download button). The log does not contain passwords or keys, but look through it before posting: it can show addresses of your network.
