# Attack protection

[All features](../FEATURES.md) · [Tiếng Việt](attack-protection.vi.md)

**Menu:** Firewall, Attack protection. Uses nftables only, no extra package.

- A page answering "is my network safe?", with blocked packets per minute.
- Point at or touch a minute of the chart to see which addresses were blocked then, why, and what kind of packets were stopped.
- Blocks port scanners and password guessers on WAN for a while; repeat offenders longer each time.
- Takes SSH and sign-in away from a LAN machine that guesses passwords (its Internet goes on).
- Limits on forwarded ports: new connections and open connections per address, and new connections altogether.
- **Block an address** by hand, **cut a device off the Internet**, and a list of addresses never to block.
- Alerts for floods, many logins and sudden rises.
- IPv6 too: attackers are blocked by their whole /64.
- Intrusion detection (IDS) is the Suricata plugin: it warns, and blocks attacking addresses if you turn that on. Choose the cards to watch in its settings. Attack protection judges how connections from WAN behave; Suricata reads inside packets and also sees your devices calling out. It does not replace attack protection.
- A flood that fills your whole line can only be stopped by your provider.
- **A LAN or VLAN machine probing the firewall** (from 0.22.5): more ports than the limit in a minute and it loses its way to the firewall for 15 minutes, keeping DHCP, DNS and the Internet. Management ports, trusted and administering addresses are left alone. Can be turned off in Attack protection.
