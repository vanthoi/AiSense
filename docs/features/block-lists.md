# Block lists

[All features](../FEATURES.md) · [Tiếng Việt](block-lists.vi.md)

**Menu:** Firewall, Block lists. Off until you turn it on. Like pfBlockerNG.

- **IP lists:** the firewall refuses connections with listed addresses, incoming, outgoing or both.
- **DNS lists:** listed names (ads, tracking, malware, fake sites, adult, gambling) do not exist for your network.
- **Sources:** ready-made lists to add with one button, such as StevenBlack, OISD, AdGuard, HaGeZi, FireHOL, Spamhaus DROP and Emerging Threats; or your own list by web address. Lists are downloaded again on a schedule; a damaged download keeps the last good copy.
- **Countries** (from 0.22.7): tab IP, **Countries**, **Add countries**. Each country then has its own line: block incoming (they cannot connect to you, you can still reach them), block outgoing, both ways, or not at all, and "log only" (nothing is blocked, only written to the log, to try it first). Each country becomes an IPv4 and an IPv6 list from ipdeny.com, renewed like any list; no key is needed. It goes by where the address is registered, and a VPN gets around it. It blocks the countries you tick; there is no "allow only these".
- **Watch only** mode for trying a list; your own always-allow and always-block entries.
- **Reports:** blocked connections and names, by list, address, name and machine; countries with a free MaxMind key. One button in the alerts lets something through.
- A block page can say which list stopped a name (plain http only).
- Can answer DNS meant for other servers, and refuse DNS over TLS from inside. DNS over HTTPS is not stopped.
- It is not a virus scanner.
