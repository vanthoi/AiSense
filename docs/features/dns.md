# DNS and dynamic DNS

[All features](../FEATURES.md) · [Tiếng Việt](dns.vi.md)

**Menu:** Services: DNS Forwarder, DNS Resolver, Dynamic DNS.

- **Forwarder:** passes questions to the servers you choose, and can test whether they answer.
- **Encrypted DNS** (DNS over TLS): your provider cannot read or change which names you ask for.
  - Not on by default; where the connection supports it the web page suggests it, with an explanation.
  - A server that does not answer over encryption is warned about on the page and through notifications.
  - After a minute of failure, with plain DNS still working, plain DNS is used for the time being and encryption comes back after five minutes at the earliest. **Never in plain text** turns this off.
- **Resolver:** looks names up itself from the root servers (unbound) with DNSSEC. Only one of the two is on.
- LAN domain, your own host names, forwarded domains, rebinding protection.
- DNS queries are not written to the log unless you turn it on.
- To spare the SSD, the DNS and DHCP log stays in memory and is saved to disk every hour and at shutdown.
- **Dynamic DNS** keeps a name pointing at your address: Cloudflare, No-IP, DuckDNS, Dynu, DynDNS and others by update address, per WAN.
  It keeps IPv4 (A) or IPv6 (AAAA) names; an IPv6 name may point at the firewall or at a server on a LAN, following the block of the provider. A change is sent within seconds. Links open the page of the provider where the key is made.
