# OpenVPN

[All features](../FEATURES.md) · [Tiếng Việt](openvpn.vi.md)

**Menu:** VPN, OpenVPN. The `openvpn` package is installed only when it is turned on.

- **Server:** certificates are made here; each person gets one `.ovpn` file. UDP or TCP, cipher, hash and TLS version to choose. Internal network only or everything; who may open the admin page.
- **Connections to other servers:** load the `.ovpn` file of a server elsewhere so that your LANs reach what is behind it.
- Who is connected now.

IPv6 is carried in the same tunnel: own addresses or some from WAN, and per user which family goes through and over which one they connect.

Per user a password can be asked besides the file. Ten wrong ones block that user for ten minutes.
