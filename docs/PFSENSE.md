# Moving from pfSense

[README](../README.md)

Under Backup & restore, choose the pfSense backup file (`config.xml`). You say which network card each interface goes to, preview the result, then load it into the draft. Nothing changes on the network until you press Apply. What is in the table below as not imported is **not a fault, no need to report it**.

| pfSense | Imported | What is left out or different |
|---|---|---|
| Interfaces: static, DHCP, PPPoE, IPv6 | Yes | IPv6 types AiSense does not have |
| VLAN, bridge, LAGG, GRE, GIF | Yes | Rules on single ports of a bridge |
| Aliases | Partly | Aliases that download their list: use Block lists |
| Rules, floating rules | Partly (with connection limits and the gateway of a rule) | "Everything but", choosing by source port or single ICMP types, floating rules without "quick" |
| Schedules | Partly | Dates, and different hours on different days |
| Port forward | Partly | "Do not forward", source port, some port ranges. Doubtful ones are imported switched off |
| Outbound NAT, 1:1 NAT | Partly | 1:1 limited to one destination |
| Virtual IP, gateway groups, static routes | Partly | Types of virtual IP AiSense does not have |
| DHCP and reservations | Partly (with MAC addresses refused, only-reserved) | Own DNS server, gateway or second range per network; reservations without a fixed address |
| DNS | Partly | Upstream servers, resolver and DNSSEC, host and domain overrides. No custom options, host aliases or access lists |
| Dynamic DNS | Partly | Providers AiSense does not have |
| Wake-on-LAN, UPnP, IGMP proxy | Yes | |
| SNMP | Yes | As version 2c. A community of "public" is left switched off. No traps |
| Traffic shaper | Partly | Only the speed of each line and limits; no queues or priorities |
| Captive portal | Partly | One portal. Not the pfSense sign-in page, nor vouchers already handed out |
| PPPoE server | Partly | One server, without its accounts |
| IPsec | Partly | Sites with a pre-shared key, and phones with name and password (they need the certificate of AiSense once). No sites with certificates |
| OpenVPN | Partly | One server, with certificates per device; outgoing connections with certificates. No password-only or shared-key servers |
| WireGuard | Partly | One interface |
| Host name, time zone, time servers | Yes | |
| **Users and their passwords** | **No** | Never: create them by hand under Users. They are sensitive, and how pfSense stores them may change |
| Admin password, web and SSH settings, management interface | **No** | This machine keeps its own |
| pfBlockerNG, Suricata, Snort packages | **No** | Set up by hand: Block lists (countries too) and the Suricata plugin (IDS and IPS) |
| Other packages, certificates no VPN uses | **No** | Set up by hand; plugins replace some packages |

The report after the import says what was left out of your file, item by item. Check it, and the pages, before pressing Apply. The file holds keys and passwords: do not attach it to a GitHub issue or send it to anyone.
