# WireGuard: remote access and site-to-site

[All features](../FEATURES.md) · [Tiếng Việt](wireguard.vi.md)

**Menu:** VPN: WireGuard, Site-to-site. No extra package.

## From a phone or laptop
1. Turn the VPN on, press **Add device**, then Apply.
2. Scan the QR code with the WireGuard app (on a computer, download the file instead).

## IPv6
Choose **IPv6 for devices**. One QR code carries IPv4 and IPv6, also when the device connects over IPv4. With **everything** through the VPN, sites that have IPv6 are reached by IPv6, the others by IPv4.
- **Own addresses** (recommended): fixed, so a new IPv6 prefix of the provider needs no new scan; DNS inside the tunnel (with everything) is a fixed address of AiSense.
- **Addresses from WAN**: public ones of the provider; scan again when the prefix changes.

Each device chooses:
- **What it gets:** IPv4 and IPv6, IPv4 only, IPv6 through the VPN with IPv4 outside it, or IPv6 only with IPv4 cut off (phones; a computer keeps its own IPv4).
- **How it connects back:** over IPv4, or over IPv6 with the name or address you enter for it (for example a Dynamic DNS name with an IPv6 record). IPv6 works only from networks that have it.

Rules and translation for this are made and removed by themselves.

Per device: internal network only (games and web keep their direct path) or everything, and whether it may open the admin page. A device can be switched off without deleting it. One entry per device.

## Joining two places
The other end may be AiSense, pfSense or any WireGuard. AiSense shows the text to paste on the other side. Enter the networks behind it and choose what it may reach. A host name is followed when its address changes; traffic for the other side never leaves unencrypted. IPv4 only.

Keys are encrypted on disk and included in backups.
