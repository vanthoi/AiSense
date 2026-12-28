# Other services

[All features](../FEATURES.md) · [Tiếng Việt](services.vi.md)

**Menu:** Services. A program is installed only when you turn its service on.

- **SNMP:** monitoring software (Zabbix, PRTG, LibreNMS) reads load, memory, disk and traffic. Version 3 or 2c, read only, never on WAN.
- **UPnP IGD & PCP:** games and programs open the ports they need, limited by your rules. Open ports are listed under Status.
- **IGMP Proxy:** multicast such as IPTV.
- **Wake-on-LAN:** switch a machine on from here.
- **UPS (NUT):** on USB or from another NUT server; shuts the machine down before the battery is empty. Not tried with a real UPS yet.
- **Cron:** commands at set times.
- **Service watchdog:** starts DHCP/DNS, PPPoE, networking and SSH again when they stop.
