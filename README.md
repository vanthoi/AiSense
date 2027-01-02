# AiSense

English | [Tiếng Việt](README.vi.md)

**[Website](https://vanthoi.github.io/AiSense/?lang=en)** · [Download](https://github.com/vanthoi/AiSense/releases) · [Report a problem](https://github.com/vanthoi/AiSense/issues/new) · [Discord](https://discord.gg/gE9pJ86jUd)

▶ [Watch the introduction video](https://youtu.be/FQQq5qJR3Bs)

**Protect your home and company in the age of AI.** Without a strong enough firewall, your computers, cameras, IoT devices and personal data are always in the sights of hackers. **AiSense** helps you protect them, like a gatekeeper on duty day and night. A firewall and router you set up yourself on Ubuntu, managed from a web page, with an AI assistant. It is inspired by the way pfSense works but written from scratch in Go on top of nftables: it contains no pfSense code and is not affiliated with Netgate.

## Is the provider’s modem enough?

It is made to get you online: seldom updated, with only a basic firewall. Put AiSense behind it (best with the modem in bridge mode) for protection against probing, blocking of bad sites, encrypted DNS, a network of their own for cameras and IoT, and a view of what each device does.

## What it does

- **Firewall:** rules, NAT, aliases, schedules, blocking of ads, bad sites and chosen countries, devices held to allowed destinations, attack protection, traffic limits
- **Network:** several WANs, PPPoE, VLAN, IPv6, Wi-Fi, DHCP, DNS
- **VPN:** WireGuard, OpenVPN, IPsec
- **Monitoring:** device map, the sites and apps of each device (off by default), timed blocking, warnings about unusual devices
- **Running it:** two firewalls for failover, automatic backups, updates that roll back, import from pfSense
- **More:** plugins (Suricata for intrusion detection and prevention (IDS/IPS), ntopng, Tailscale...), and an AI assistant that proposes settings which you approve

In full: [list of features](docs/FEATURES.md).

You say what you want; the rules, NAT and the rest are made by fixed program rules (not by an AI), and all are shown for you to check: [AiSense does the hard part](docs/features/automatic.md).

## Install

Three steps: **(1)** install Ubuntu Server on the machine (start it from a USB stick and answer the questions; its disk is erased), **(2)** paste the few commands below to install AiSense and say which port goes to the Internet and which to your own network, **(3)** after the restart, everything is done on a web page.

Needs **Ubuntu Server 26.04 or newer** (choose *minimized*), a 64-bit machine (x86-64, or ARM64, not yet tried on real hardware), **at least 2 network cards**, dedicated to this. The package brings what it needs, so it installs without Internet.

Download the `.tar.gz` and `.tar.gz.sha256` files from [Releases](https://github.com/vanthoi/AiSense/releases). In the first line, put the version you downloaded:

```bash
V=0.22.7   # the version to install
sha256sum -c aisense-$V-linux-amd64.tar.gz.sha256   # must say OK
tar xzf aisense-$V-linux-amd64.tar.gz && cd aisense-$V-linux-amd64
sudo ./install.sh          # asks whether to assign cards automatically or by hand
sudo reboot
```

Open `https://<LAN IP>:8443` and sign in as `admin`. The browser warns because the certificate is self-signed. Forgot the password: `sudo aisense passwd`. Remove: `sudo ./uninstall.sh` (cleanly or keeping the settings, see [how](docs/OPERATIONS.md#remove-aisense)).

## Privacy

- **Monitoring of sites and apps** is off by default. It sees names and addresses, not contents. Tell the people on your network and keep to the law where you are.
- **The AI assistant** sends only when you press Send, with passwords and keys removed; it changes nothing by itself.
- **Anonymous statistics** (on by default): once a day a random ID and the version number, to count machines. Turn it off under System, General settings.

## Source and security

The whole source is here: `make build` builds it with Go. The code was written with the help of an AI and **has not been audited by anyone independent**. Found a security hole? Please report it privately, see [SECURITY.md](SECURITY.md). Plugins are programs of their authors and run on your firewall: install only those you trust.

## Documentation

[Features](docs/FEATURES.md) · [Coming from pfSense](docs/PFSENSE.md) · [Operations](docs/OPERATIONS.md) · [Failover pair](docs/HA.md) · [Sync between places](docs/SITESYNC.md) · [Writing plugins](docs/PLUGIN.md) · [What was tested](docs/TESTING.md) · [Changes](docs/CHANGELOG.md)

## Support AiSense

If AiSense keeps your network safe and running smoothly, buy its author a coffee. Every gift, however small, helps the project stay cared for and keep growing. Thank you!

- USDT on **BNB Smart Chain (BEP20)**: `0x2e9795d38ef3fdd8ad6debad3fddb0d2a61e6503`
- Send only USDT over that network; money sent any other way is lost.

## License

Free of charge for any lawful use, including at work. It may not be bought or sold. See [LICENSE](LICENSE).
