# Several WANs and routing

[All features](../FEATURES.md) · [Tiếng Việt](multi-wan.vi.md)

**Menu:** System, Routing. State: Status, Gateways.

- A second WAN takes over when the cable is out or the Internet behind the line is gone. Each gateway has a monitor address, and latency and packet loss are shown.
- **Default gateway:** automatic (the first WAN that works, and back again), a group, or one WAN only.
- **Gateway groups:** tiers and weights. The lowest tier is used first; WANs in the same tier share the load.
- **Sticky connections:** keep each machine on one WAN when the load is shared.
- **Per rule:** a firewall rule can choose its gateway, optionally that one only.
- **Static routes** to networks behind another router.
- Several PPPoE connections, each dialled on its own.
- Port forwards, the admin page and the VPN answer on every WAN.
- For OSPF and BGP there is a plugin.
