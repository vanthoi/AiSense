# WireGuard: remote access and site-to-site

[All features](../FEATURES.md) · [Tiếng Việt](wireguard.vi.md)

**Menu:** VPN: WireGuard, Site-to-site. No extra package.

## From a phone or laptop
1. Turn the VPN on, press **Add device**, then Apply.
2. Scan the QR code with the WireGuard app.

Per device: home network only (games and web keep their direct path) or everything, and whether it may open the admin page. A device can be switched off without deleting it. One entry per device.

## Joining two places
The other end may be AiSense, pfSense or any WireGuard. AiSense shows the text to paste on the other side. Enter the networks behind it and choose what it may reach. A host name is followed when its address changes; traffic for the other side never leaves unencrypted. IPv4 only.

Keys are encrypted on disk and included in backups.
