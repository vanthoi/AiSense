# Changes

English | [Tiếng Việt](CHANGELOG.vi.md)

## 0.22.2 (29 December 2026)

**New**
- Anonymous statistics: once a day a random number and the version are sent to the author. The server notes the country and keeps no IP address. **On by default**, also after an update; turn it off under General settings, "Anonymous statistics". The same page says what is sent.

## 0.22.1 (28 December 2026)

**New**
- SNMP for monitoring software; an HA standby installs missing packages itself.
- **Report a problem** page (Diagnostics): choose the failing part and AiSense puts its log into one file (public IPs, MACs, e-mail and user names hidden) to attach to a GitHub issue.
- About page; freeware license, not to be bought or sold.
- Delete buttons that could not be seen on several pages.
- Update Ubuntu from the Updates page, with a log and what to do after; the installer offers to update Ubuntu first.
- pfSense import: bridges, LAGGs, GRE/GIF tunnels and unused VLANs; you say which card each port is.
- Outbound NAT: the four modes are all in sight, each described, with their own Save button, and a table shows what is translated automatically.
- pfSense import: IPsec, OpenVPN (server and outgoing connections) and WireGuard, with their keys, so that devices connect as before. Users are not imported.
- pfSense import: Wake-on-LAN, UPnP, IGMP proxy, captive portal, PPPoE server and bandwidth limits. It now sees the unused cards of the machine.
- WireGuard on an HA pair runs on the one in charge alone, so clients are not drawn to the other one.
- HA: open connections (video, downloads) no longer break when the primary is back and takes over again. A machine that starts asks the other for all connections, and waits 15 seconds before taking over.
- HA: the standby no longer loses the Internet with a shared WAN address; no more false "disk can only be read".
- Progress bars for both updates; the log says where a new version came from. The page no longer asks for an update server.
- A "More time" button in the last 10 seconds of a configuration on trial.
- The AI assistant drafts most settings: see old and new, Preview opens the page, you press Apply. Passwords are typed by you. The assistant is told what goes into every field.
- High availability with two machines.
- Updates from the web page: signed releases, going back by itself when one fails.
- Warning bell: disk, memory, processor temperature, services that failed to start, a stop without shutting down, a failed update, password guessing.
- Disk cleaning by itself: old logs daily, more when the disk is 90% full. New installations keep 30 days of logs.
- Logs of updates, of plugin installations and of hardware errors (Machine tab); the size of the logs.
- Icons to restart, stop, configure and read the log at the head of each page.
- Traffic per device, Let's Encrypt certificates, UPS (NUT), Suricata plugin.

**Fixed**
- The assistant can now create new networks (VLAN, LAN, WAN, Wi-Fi), sees the unused cards and can use a schedule it makes in the same proposal; its proposals read more clearly.
- The **View** button of a warning about changed rules or a damaged configuration opened the Overview instead of the Rule check.
- The daily log rotation no longer fails on a machine with the OSPF & BGP plugin and no `rsyslog`.
- Clearer words: LAGG with LACP combines bandwidth; the high availability page speaks of firewalls, not machines.
- HA with a shared WAN address: the machine in waiting no longer loses the Internet.
- No more false "disk can only be read" warning, or disk errors from an empty floppy/CD drive.
- A network port without configuration no longer asks for an address when a cable is plugged in.
- No more false "the kernel has no WireGuard/PPPoE driver" warning.
- Apply asks to install the packages a draft needs (assistant, restore, pfSense import); before, the service did not start.
- A block rule drafted by the assistant goes to the top; behind the allow-all rule it did nothing.
- Two interfaces can no longer be given the same network; a warning when WAN gets an address in the network of LAN.
- Updating the block lists restarts DHCP/DNS once instead of several times.
- A log held in RAM after a full disk is written to the disk again.
- A failed package installation keeps what `apt` really said.
- The ntopng plugin writes far less to the disk.
- Without Internet, pages say so in plain words instead of showing a technical error.

**When upgrading**
- A machine on 0.22.0 is upgraded by hand once; later versions can be installed from the web page.
- An upgraded machine keeps its log settings; set 30 days yourself.

**Not tried on a real machine yet**
- Let's Encrypt and UPS.
