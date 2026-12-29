# DHCP

[All features](../FEATURES.md) · [Tiếng Việt](dhcp.vi.md)

**Menu:** Services: DHCP Server, DHCPv6 Server, Router Advertisement, DHCP Relay. Status: DHCP leases.

- Gives the machines of each LAN their address, gateway and DNS.
- Address range, lease time, another gateway or DNS servers if wanted, domain name.
- **Fixed IPs** by MAC address, with a machine name. In the list of leases one button makes an address fixed. The list is sorted by address, can be searched, and shows which machines are still on. The name, IP and MAC are filled in from what the machine has now.
- **Keeping machines out:** block chosen MAC addresses, or give addresses only to machines with a fixed one; from the list of leases a machine can be blocked by MAC address or by IP.
- A LAN with DHCP may ask the firewall for names (and for the time, when the time server is on) without a rule of your own; your block rules still come first.
- **DHCPv6 Server** and **Router Advertisement** for IPv6.
- **Relay** (IPv4 and IPv6) to a DHCP server in another network: several servers, circuit ID and agent ID (option 82), interface ID (option 18).
