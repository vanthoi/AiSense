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

## Suricata: IDS and IPS
- **IDS** (default): listens to a copy of the traffic and warns. The network is not slowed.
- **IPS** (tick it in the plugin settings, from 0.22.7): packets the firewall lets through wait for Suricata; those matching a rule marked to drop do not pass. It drops **malware**, or **malware and attacks**.
  - Two ways, chosen in **IPS inspects**:
    - **Whole connection** (default): full protection, **much slower**.
    - **Start of each connection**: about the first megabyte of a TCP connection, the rest goes straight through. Much faster; malware deep in a large file, or a command sent late on a connection kept open, gets through.
  - Measured on an 8-core virtual machine (one connection / eight): without IPS about 1.1 Gbit/s and more / 1 Gbit/s; whole 0.3 / 0.45; start only 0.75 / 0.95. Try your speed after turning it on.
  - While Suricata starts, is stopped or overloaded, packets pass unchecked and the network stays up. A hang is noticed after about 10 seconds.
  - A rule can be wrong: when a site or game breaks, look for "Dropped" on the Suricata page, or turn IPS off.
  - HTTPS content is not read; traffic sent to the firewall itself is not inspected.
  - While on, the plugin also has the right to change the network of this machine.
