# AiSense

English | [Tiếng Việt](README.vi.md)

**[Website](https://vanthoi.github.io/AiSense/?lang=en)** · [Download](https://github.com/vanthoi/AiSense/releases) · [Report a problem](https://github.com/vanthoi/AiSense/issues/new) · [Discord](https://discord.gg/gE9pJ86jUd) · [Reddit](https://www.reddit.com/r/AiSenseFirewall/)

▶ [Watch the introduction video](https://youtu.be/FQQq5qJR3Bs)

A firewall and router for Ubuntu, managed from a web page, with an AI assistant. It is inspired by the way pfSense works but written from scratch in Go on top of nftables: it contains no pfSense code and is not affiliated with Netgate.

## Main features

- Firewall, NAT, aliases, schedules, block lists, attack protection, bandwidth limits
- Several WANs, PPPoE, VLAN, bridge, LAGG, IPv6, Wi-Fi
- DHCP, DNS, dynamic DNS, captive portal, PPPoE server
- VPN: WireGuard, OpenVPN, IPsec
- Two machines for high availability, automatic backups, updates that roll back when they fail
- SNMP, UPnP, IPTV (IGMP proxy), Wake-on-LAN, UPS, scheduled commands, service watchdog
- Traffic per device, system logs, packet capture, notifications by e-mail, Telegram or webhook
- Users with rights, RADIUS and LDAP sign-in; importing settings from pfSense
- Plugins (Suricata, ntopng, Tailscale, OSPF & BGP, mDNS), and an AI assistant that proposes settings (applied only after you approve)

## Documents

| About | File |
|---|---|
| All features | [docs/FEATURES.md](docs/FEATURES.md) |
| Moving from pfSense: what is imported and what is not | [docs/PFSENSE.md](docs/PFSENSE.md) |
| High availability (two machines) | [docs/HA.md](docs/HA.md) |
| Updates, logs, passwords and keys | [docs/OPERATIONS.md](docs/OPERATIONS.md) |
| Writing plugins | [docs/PLUGIN.md](docs/PLUGIN.md) |
| What has been tested | [docs/TESTING.md](docs/TESTING.md) |
| Changes by version | [docs/CHANGELOG.md](docs/CHANGELOG.md) |

## Installation

You need Ubuntu Server 26.04 or newer on 64-bit Intel/AMD (x86-64, older ones too) or 64-bit ARM (ARM64, new and not yet tried on real hardware); one package holds both. 32-bit machines are not supported, with netplan and **at least 2 network cards**. A dedicated machine is recommended.

**Ubuntu packages needed:** `nftables`, `dnsmasq`, `chrony` (and a few libraries with them). A new Ubuntu Server, above all the *minimized* one, **lacks** them. The release package **brings them** for both Intel/AMD and ARM64 in its `packages/` folder, so it installs on a machine with no Internet yet. Services turned on later (OpenVPN, IPsec, Wi-Fi…) download their packages then, which needs the Internet.

> **Recommended:** install from `ubuntu-26.04.1-live-server-amd64.iso` or newer, and on the installer's type screen choose **Ubuntu Server (minimized)**. The machine is lighter, has fewer programs to update and runs stably.

Download the newest `.tar.gz` and `.tar.gz.sha256` from [Releases](https://github.com/vanthoi/AiSense/releases), and put that version number in place of `X.Y.Z`:

```bash
sha256sum -c aisense-X.Y.Z-linux-amd64.tar.gz.sha256   # must say OK
tar xzf aisense-X.Y.Z-linux-amd64.tar.gz && cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh          # asks whether to assign cards automatically or by hand
sudo reboot
```

Without questions: `sudo ./install.sh --auto --yes`, or name the cards: `--wan ens33 --lan 00:0c:29:aa:bb:cc`. To preview without writing anything: `./aisense setup --auto --yes --dry-run`. In Vietnamese: add `--lang vi`.

Cards get the fixed names `wan0`, `lan0`, `opt1`... tied to their MAC addresses by `/etc/systemd/network/10-aisense-*.link`, so moving a card to another slot does not mix up WAN and LAN. Existing netplan files are moved to `/var/lib/aisense/netplan-backup`. To replace a card or change roles, run `sudo aisense setup` again, then `sudo update-initramfs -u && sudo reboot`.

**Management card (recommended, needs 3 cards):** `mgmt0` always accepts SSH and the web page and never becomes the default route. Automatic assignment picks the card carrying your SSH session if another card reaches the Internet; or use `--mgmt ens34`. Because it takes no default route, it can only be reached from machines on its own network.

Open `https://<LAN IP>:8443` and sign in as `admin`. The certificate is self-signed, so the browser will warn you. Forgotten password: `sudo aisense passwd`. Removal: `sudo ./uninstall.sh`; it asks whether to delete settings and accounts too (`--purge` deletes, `--keep` keeps).

## Plugins

**System, Plugins** offers the plugins published at [AiSense-Plugins](https://github.com/vanthoi/AiSense-Plugins). Before installing you see the permissions, the packages and any package source a plugin asks for. Your own plugin: paste its GitHub address or upload the file. Writing one: [PLUGIN.md](docs/PLUGIN.md).

## AI assistant

Enter an API key of Claude, OpenAI or Google with the **Provider** button on the AI assistant page. For Claude, the default model is `claude-opus-5-6` (it requires 30-day data retention at Anthropic); change it with `AISENSE_MODEL` in `/etc/aisense/aisense.env`. When you ask something, your question, the configuration (without passwords), the status and related logs, including IP addresses, are sent to the provider you chose. Everything else works without a key.

## Languages

English is the default. Pick another language on the web page; each browser remembers its own. On the command line use `--lang vi` with the installer or put the variable after `sudo`: `sudo AISENSE_LANG=vi aisense nics`. Logs on the machine are always in English and are translated when the page shows them.

## Trust

Every release comes with a SHA-256 checksum and a signature. The AI API key is yours, stored encrypted on your own machine; what you ask goes straight to the provider you choose.

## Anonymous statistics

From version 0.22.2, AiSense sends its author a sign of life once a day, **to know how many machines use it and in which countries, so that effort goes where it is needed**. Only a random number and the version are sent. The server notes the country and keeps no IP address; nothing about your network, settings or traffic is sent. It is on by default. Turn it off under **System, General settings: Anonymous statistics** (nothing is sent in the first 15 minutes).

## Testing

What is tested, the results and what is not tested yet: [docs/TESTING.md](docs/TESTING.md).

## License

Free of charge for any lawful use, including at work. It may not be bought or sold. See [LICENSE](LICENSE).
