# AiSense

English | [Tiếng Việt](README.vi.md)

A firewall and router for Ubuntu, managed from a web page, with an AI assistant. It is inspired by the way pfSense works but written from scratch in Go on top of nftables: it contains no pfSense code and is not affiliated with Netgate.

## Features in 0.21

- Bandwidth: download and upload speed of each WAN, queued with CAKE so that one download does not make games and calls wait.
- Diagnostics: ping, traceroute, DNS lookup, port test, ARP/NDP, routes, connections, sockets, processes, running rules, packet capture (pcap), restart and shut down.
- Wake-on-LAN, Dynamic DNS, schedules for rules, speed limits per machine, virtual IPs, graphs of a week, own web certificate, list of system updates, reset of rules and services.
- Block page: a blocked name can show which list stopped it (plain http only; https is refused at once).
- Date, time zone and NTP; LAN domain, host names, forwarded domains and rebinding protection for DNS.
- Block lists, like pfBlockerNG: bad addresses (IPv4 and IPv6, incoming, outgoing or both) and names (ads, tracking, malware, adult) from lists that others keep up to date, with ready-made sources to tick. Watch only mode, your own allow and block entries, reports by list, address, name and machine, countries with a free MaxMind key, and one button in the alerts to let something through. Off until you turn it on.
- Service watchdog for the SSH server too: notices a server that hangs, or runs although it is turned off
- IPv6 like pfSense: WAN by DHCPv6 (with prefix delegation), SLAAC or static address, over PPPoE as well; LAN by tracking the prefix of WAN or static; Router Advertisement per LAN with the modes of pfSense (Router Only, Unmanaged, Stateless, Assisted, Managed), and a DHCPv6 server that can be turned on separately; NAT66 for when no prefix is delegated. Not over PPPoE yet.
- DHCP relay and DHCPv6 relay to a server in another network
- VPN (WireGuard): reach the home network from a phone or laptop by scanning a QR code. Per device: home network only, so that games and web keep their own direct path, or everything; and whether it may open the admin page. Uses the WireGuard in the kernel, no extra package. Keys are encrypted on disk and included in backups.
- IPsec (strongSwan): tunnels to other gateways such as pfSense (IKEv2/IKEv1, pre-shared key), and the VPN built into Windows, iPhone, Mac and Android (IKEv2 with user name and password). Installed only when used.
- OpenVPN: a server with its certificates made here and one `.ovpn` file per person, and connections to OpenVPN servers elsewhere. The `openvpn` package is installed only when it is turned on.
- IPTV (IGMP proxy), UPnP IGD & PCP, e-mail/Telegram/webhook notifications, scheduled commands, graphs and traffic by host.
- Site-to-site VPN (WireGuard): joins the network of another place with yours, with AiSense, pfSense or any WireGuard on the other end. Choose what the other side may reach; a host name is followed when its address changes; traffic for the other side never leaves unencrypted.
- SSH page: off, keys only or with passwords, port, keys made or pasted per account. Untouched until you save it; a change that locks you out is undone.
- Firewall, Attack protection: blocks port scanners and password guessers on WAN for a while, takes SSH and sign-in away from LAN machines that guess passwords, limits connections to forwarded ports, reports floods and sudden rises, lists blocked addresses. nftables only, no extra package.
- Services, Service watchdog: starts DHCP/DNS, PPPoE and networking again when they stop. PPPoE reconnects after an adjustable time and closes the session left over from a power cut.
- Services, Auto backup: copies the core settings (no plugins) every 30 minutes (adjustable) if something changed, with checksums. A file damaged by a power cut is restored at boot, before the network comes up; if no rule file loads, everything is blocked except administration from inside.
- Attack protection for IPv6 too: scans of ports and of machines, password guessing and floods; attackers are blocked by their whole /64
- Interface assignments on the web page: choose which card is WAN, LAN and so on, trade cards, add or remove interfaces. Works at once and is undone unless confirmed
- DHCP and DHCPv6 relay of its own: several servers, circuit ID and agent ID (option 82), also for a LAN that follows the prefix of WAN
- Ports as in pfSense, as tabs on the assignment page: interface groups (one rule for several interfaces, checked before their own rules), VLANs with 802.1p priority, bridges (several cards as one LAN), PPPs (PPPoE on a card or a VLAN, moved to another card in one step)
- Several WANs as in pfSense (System, Routing): the second takes over when the cable is out or the Internet behind the line is gone, gateway groups with tiers and weights to share the load, limits for packet loss and latency, a gateway per rule (optionally that one only), static routes. Several PPPoE connections, each dialled on its own. Port forwards, the admin page and the VPN answer on every WAN
- Wi-Fi access point: 2.4 and 5 GHz, and 6 GHz where the card and the country allow it; Wi-Fi 6 and older, WPA2/WPA3, in the LAN or as a separate network. Needs a card that can be an access point, and the Ubuntu packages hostapd and iw, which the page installs when asked
- Separate logs for DHCP and DNS
- Interface pages laid out like pfSense: enable, type, MAC, MTU, MSS, static address, PPPoE, blocking of private and bogon sources (also for port forwards). PPPoE uses MTU 1492; 1500 works where the provider supports RFC 4638.
- Rules per interface (pass, block, reject), checked from top to bottom, blocked by default; aliases; IPv4 and IPv6
- WAN by DHCP, static address or PPPoE
- MAC address change per card, for providers that only accept a registered device, and an MSS limit per interface
- Automatic NAT to the Internet, port forwarding, Floating rules, LAGG, GRE and GIF tunnels, NAT reflection, 1:1 NAT, outbound NAT (automatic, hybrid, manual, off)
- DNS: forwarding, encrypted (DNS over TLS) or resolved by AiSense itself (unbound), with DNSSEC
- DHCP server, DNS forwarding (dnsmasq), DNS encryption (DNS over TLS, systemd-resolved)
- Firewall log, most blocked sources and ports, signs of port scans
- Draft, trial, confirm: without confirmation within 60 seconds (180 when addresses change) the previous configuration returns. A reboot restores it too.
- Integrity check every minute: rules changed, deleted or inserted in the kernel or the boot file are restored and reported. It cannot stop someone who already has root, because they can turn AiSense off.
- The admin page runs apart from root: `aisense-web` listens on the network as a user without rights that sees none of the settings, keys or programs of the machine. The part that changes the firewall is reached only through a local socket and checks the sign-in of every request itself, and keeps only the rights a firewall needs.
- Logs that lead to the fault: every line names its module, source file and line. `sudo aisense log -level detail` shows all parts as one story, and the Logs page can filter and download it. Passwords are never logged.
- Survives a bad Ubuntu update, even offline: it keeps a copy of the last nft that worked and the packages of nftables, dnsmasq and iproute2, tests them after every update, goes back by itself and pauses only the update that failed. If no rules can be loaded at all, WAN stays off instead of open.
- AI assistant that reads the configuration and logs and proposes changes. A proposal enters the draft only after you approve it.
- One place for all logs: firewall, PPPoE, DHCP and DNS, network cards, AiSense, each plugin
- Plugins installed from a GitHub address, isolated, able only to propose rule changes. Standard for authors: [PLUGIN.md](docs/PLUGIN.md)
- User accounts with full control or view only, one list for all services
- Backup & restore on any machine, encrypted with a password you choose
- English and Vietnamese

Not available yet: IDS/IPS, HA, RADIUS/LDAP, captive portal.

## Installation

You need Ubuntu Server 26.04 or newer on 64-bit Intel/AMD, with netplan and **at least 2 network cards**. A dedicated machine is recommended.

Download the newest `.tar.gz` and `.tar.gz.sha256` from [Releases](https://github.com/vanthoi/AiSense/releases), and put that version number in place of `0.22.0`:

```bash
sha256sum -c aisense-0.22.0-linux-amd64.tar.gz.sha256   # must say OK
tar xzf aisense-0.22.0-linux-amd64.tar.gz && cd aisense-0.22.0-linux-amd64
sudo ./install.sh          # asks whether to assign cards automatically or by hand
sudo reboot
```

Without questions: `sudo ./install.sh --auto --yes`, or name the cards: `--wan ens33 --lan 00:0c:29:aa:bb:cc`. To preview without writing anything: `./aisense setup --auto --yes --dry-run`. In Vietnamese: add `--lang vi`.

Cards get the fixed names `wan0`, `lan0`, `opt1`... tied to their MAC addresses by `/etc/systemd/network/10-aisense-*.link`, so moving a card to another slot does not mix up WAN and LAN. Existing netplan files are moved to `/var/lib/aisense/netplan-backup`. To replace a card or change roles, run `sudo aisense setup` again, then `sudo update-initramfs -u && sudo reboot`.

**Management card (recommended, needs 3 cards):** `mgmt0` always accepts SSH and the web page and never becomes the default route. Automatic assignment picks the card carrying your SSH session if another card reaches the Internet; or use `--mgmt ens34`. Because it takes no default route, it can only be reached from machines on its own network.

Open `https://<LAN IP>:8443` and sign in as `admin`. The certificate is self-signed, so the browser will warn you. Forgotten password: `sudo aisense passwd`. Removal: `sudo ./uninstall.sh`.

## Updates

AiSense asks GitHub once a day and **only tells** you about a new version. Set `vanthoi/AiSense` as the update server on the **Updates** page. To upgrade, download the new release, make a backup, run `sudo ./install.sh` from it (an installed machine is only upgraded: cards and configuration stay) and reboot.

## Plugins

**System, Plugins** offers the plugins published at [AiSense-Plugins](https://github.com/vanthoi/AiSense-Plugins). Before installing you see the permissions, the packages and any package source a plugin asks for. Your own plugin: paste its GitHub address or upload the file. Writing one: [PLUGIN.md](docs/PLUGIN.md).

## AI assistant

Enter an API key of Claude, OpenAI or Google with the **Provider** button on the AI assistant page. For Claude, The default model is `claude-opus-5-6` (it requires 30-day data retention at Anthropic); change it with `AISENSE_MODEL` in `/etc/aisense/aisense.env`. When you ask something, your question, the configuration (without passwords), the status and related logs, including IP addresses, are sent to the provider you chose. Everything else works without a key.

## Passwords and keys

- The admin password is stored as a one-way hash.
- The PPPoE password, the VPN keys, the Claude API key and password settings of plugins are encrypted (AES-256-GCM) before they are written to disk, saved configurations included. They are never sent to the web page or the assistant. The one exception is the QR code or file of a VPN device, which only an admin can open.
- The encryption key belongs to the machine and is itself protected by `systemd-creds`. Configuration files copied by hand to another machine work there, but these passwords have to be entered again.
- **Backup** (Diagnostics, Backup & restore) creates one file for any machine, encrypted with a password you choose. On the new machine, install AiSense, load the file and enter that password: everything returns, passwords included, and WAN and LAN settings move to the new cards. Without the password the file cannot be opened.
- This protects copies and backups of the AiSense files. It cannot protect against someone who has root on the machine or a copy of the whole disk; use full disk encryption for the latter. The Overview page warns when `sudo` needs no password or SSH accepts passwords.
- A signed-in session works only from the address it was started from. If its cookie is used from anywhere else, it ends at once and this is logged.

## Languages

English is the default. Pick another language on the web page; each browser remembers its own. On the command line use `--lang vi` with the installer or put the variable after `sudo`: `sudo AISENSE_LANG=vi aisense nics`. Logs on the machine are always in English and are translated when the page shows them.

## Development

```bash
make build      # uses /mnt/aisense-ram/gocache if it exists
make test       # unit tests
make e2e        # real packets through nftables in a namespace, no root needed
make package    # dist/aisense-X.Y.Z-linux-amd64.tar.gz
```

Coding and translation rules: [CONTRIBUTING.md](docs/CONTRIBUTING.md).

`internal/config` model and validation; `compile` generates nftables, dnsmasq, netplan and .link files; `engine` draft, apply, restore; `nic` card detection; `netlog` logs; `ai` assistant; `plugin` plugin installation and isolation; `pppoe` PPPoE client; `wg` WireGuard over netlink; `i18n` translations; `web` API and page.
