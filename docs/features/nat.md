# NAT and virtual IPs

[All features](../FEATURES.md) · [Tiếng Việt](nat.vi.md)

**Menu:** Firewall: NAT, Virtual IP.

- **Port forwarding:** make a service on the LAN reachable from outside. The way to the machine opens by itself. You choose who may come in: anywhere, one address, a network or an alias.
- **NAT reflection** lets machines inside use the outside address too.
- **NAT 1:1:** one machine gets an outside address of its own.
- **Outbound NAT:** Automatic (right for almost everyone), Hybrid (your rules first), Manual (only your rules), No translation. A table shows what is translated automatically. It can also translate towards an inside port, to reach a modem or SFP module behind it.
- **Virtual IP:** more addresses on an interface.
- Redirects AiSense adds by itself are shown on the NAT page too (read only), with the function that made them.
