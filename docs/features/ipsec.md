# IPsec

[All features](../FEATURES.md) · [Tiếng Việt](ipsec.vi.md)

**Menu:** VPN, IPsec. strongSwan is installed only when it is used.

- **Tunnels** to other gateways such as pfSense: IKEv2 or IKEv1, pre-shared key, encryption, hash, DH and PFS groups, lifetimes. Both sides must match.
- **Phones and computers:** the VPN built into Windows, iPhone, Mac and Android (IKEv2 with user name and password). Each device installs the certificate of AiSense once.

Phones and computers can get IPv6 in the tunnel too (own addresses or from WAN). Site-to-site tunnels are IPv4 only.
