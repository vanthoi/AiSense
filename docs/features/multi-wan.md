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

- **Where does the ping go?** The target stands next to the time, for example "to DNS Google"; the **i** lists the pinged addresses and where to change them. The time applies to those servers only.
- **How much it pings:** with **2 or more WANs** one packet a second to each address, to change over quickly. With **one WAN** one every 5 seconds, since there is no other way to move to (from 0.22.5). Each WAN asks 2 addresses, 2 more with IPv6. These are tiny ICMP pings, not DNS queries. No answer at all for **6 seconds** (one WAN: **30 seconds**) counts as down; it is used again after **5 seconds** of working. On a line paid by volume, or when the provider blocks ping, choose **Do not monitor** on the Gateway tab; PPPoE on demand is never pinged.
- **Two WANs and worried that a public DNS stops answering ping?** On the **Gateway** tab set **Monitor IP** to an address you trust, such as a server of your company on the Internet. Give **at least 2**: with only one, its being off makes every WAN look down. It must answer ping, be reachable through every WAN and lie beyond the provider (not their router, which answers while the Internet behind it is gone).
