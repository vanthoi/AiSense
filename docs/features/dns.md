# DNS and dynamic DNS

[All features](../FEATURES.md) · [Tiếng Việt](dns.vi.md)

**Menu:** Services: DNS Forwarder, DNS Resolver, Dynamic DNS.

- **Forwarder:** passes questions to the servers you choose, optionally encrypted (DNS over TLS), and can test whether they answer.
- **Resolver:** looks names up itself from the root servers (unbound) with DNSSEC. Only one of the two is on.
- LAN domain, your own host names, forwarded domains, rebinding protection.
- DNS queries are not written to the log unless you turn it on.
- To spare the SSD, the DNS and DHCP log stays in memory and is saved to disk every hour and at shutdown.
- **Dynamic DNS** keeps a name pointing at your address: Cloudflare, No-IP, DuckDNS, Dynu, DynDNS and others by update address, per WAN.
  It keeps IPv4 (A) or IPv6 (AAAA) names; an IPv6 name may point at the firewall or at a server on a LAN, following the block of the provider. A change is sent within seconds. Links open the page of the provider where the key is made.
