# Attack protection

[All features](../FEATURES.md) · [Tiếng Việt](attack-protection.vi.md)

**Menu:** Firewall, Attack protection. Uses nftables only, no extra package.

- A page answering "is my network safe?", with blocked packets per minute.
- Blocks port scanners and password guessers on WAN for a while; repeat offenders longer each time.
- Takes SSH and sign-in away from a LAN machine that guesses passwords (its Internet goes on).
- Limits on forwarded ports: new connections and open connections per address, and new connections altogether.
- **Block an address** by hand, **cut a device off the Internet**, and a list of addresses never to block.
- Alerts for floods, many logins and sudden rises.
- IPv6 too: attackers are blocked by their whole /64.
- Intrusion detection (IDS/IPS) is the Suricata plugin.
- A flood that fills your whole line can only be stopped by your provider.
