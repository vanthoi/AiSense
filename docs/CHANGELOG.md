# Changes

English | [Tiếng Việt](CHANGELOG.vi.md)

## 0.22.8 (2 January 2027)

**Fixed**
- PPPoE is no longer restarted by an Ubuntu update of a library it uses; it takes the new one the next time it is started.
- The page no longer says to check the VPN when it loses the firewall; a restart is counted in seconds.
- Saving a Wi-Fi network without a change no longer moves it into the LAN.
- Blocking time and time zone values that are too large are refused; the saved copy of a deleted block list is removed.

**Added**
- Deleting or tightening a rule, port forward or VPN permission ends the connections that used it.
- Updating AiSense can restart PPPoE too, if ticked.
- More explanations under fields and behind "i".

## 0.22.7 (2 January 2027)

**Fixed**
- The **Don't-Fragment** option (General settings, Advanced) is removed: the current Ubuntu kernel ignores it, so it did nothing.
- A VLAN on a card is now removed from the system with its interface; one left behind made the card under it fail when the VLAN was added again.

**Added**
- **Guests** (Firewall): a device never seen before is reported; make it internal, a guest or blocked, or have new ones become guests at once. Guests: Internet or not, chosen own networks and addresses, ports, speed limit, hours; never the admin page or SSH.
- **Guest network** (Guests page): one dialog makes the VLAN or uses a card, with address, DHCP and rules, and takes them away again; or applies the guest limits to a network that exists. Every device there is a guest. The network it made is changed in the same dialog (name, card, VLAN, address, range).
- Messages are easier to read: each line starts with a picture of its kind, with 🚨 in front when it is urgent; a chat message has no heading unless the firewall has a name of its own.
- A long chat message is sent in parts: Discord cut it off and Telegram refused it.
- While AiSense restarts (an update, say) the page is locked and goes on by itself; nothing pressed then is lost unnoticed.
- A device of the guest network can be renamed and forgotten (it was refused as "not known"). A forgotten device that has left no longer comes straight back.
- An "i" beside every choice of schedule, with a link to the Schedules page.
- "A new device on the network" is its own line under notifications (it was counted with attack alerts).
- Telegram and webhook messages no longer show the latest event twice.
- A message about an attack has one line for each reason, with the addresses blocked for it (10 named, the rest counted).
- On a phone, Sites and apps shows short lists with a button for the rest; the Guests page hides internal devices; Open web page uses port 80 when both answer.
- Alias values may be separated by commas; the DHCP range of a new server is filled in from the address of the network.
- **Children** (plugin, install only if you need it): filters the web on the devices you tick, at home and through your VPN. Adult sites and safe search, gambling, apps with their logos, VPNs and encrypted DNS, your own sites; hours without Internet, "Cut off now", "30 more minutes"; records the site names only while you switch watching on. What it keeps is never part of a backup.
- For plugin authors: permission `filter` (answer the DNS of chosen devices, cut them off the Internet) and forms on a plugin's page.
- **Block countries** (Firewall, Block lists): one line per country: block incoming, outgoing, both or nothing, or log only.
- **Device limits** (Firewall): chosen devices reach only the domain names, addresses and ports you list, whatever the rules allow; with a log-only mode.
- DHCP leases: **Open web page** for a machine that has one, and **Wake** for a computer that is off.
- **Suricata IPS** (plugin 1.1.0, off by default): drops attack packets before they pass. Inspects the whole of each connection (default) or only its start (much faster, protects less). While Suricata starts, is stopped or hangs, packets pass unchecked.
- The AI assistant can look at the Internet lines (ping, delay, loss), the list of machines, their traffic and the VPN connections.
- Data about people is sent only after you **allow** it in a form shown in the middle of the question. Two groups: information about the machines; the firewall log and VPN. Once allowed, it is not asked again in that conversation.
- A question that does not say which machine, which site or since when is asked back first.

## 0.22.6 (1 January 2027)

**Added**
- Block and Reject rules have **Cut open connections**: ended when applied, matching the rule's source, destination, protocol and ports.
- The rule list marks rules that **never apply** because a rule in front covers them (or are not needed, if the action is the same).
- **Encrypted DNS**: suggested where the connection supports it (not on by default), with an "i" that explains it.
- Encrypted DNS that does not answer is warned about on the Overview and through notifications (group Internet).
- After a minute of failure, with plain DNS still working, plain DNS is used for the time being; encryption comes back after five minutes at the earliest. "Never in plain text" turns this off.

**Fixed**
- The HaGeZi block lists (Pro, Threat Intelligence) could not be downloaded since GitHub suspended the author's account. They now come from the author's GitLab mirror; addresses already saved are moved by themselves.
- An update of AiSense no longer restarts PPPoE (the line drops for a moment) when the PPPoE code is unchanged. The first update to this version still restarts it once.
- After an update from the web page the downloaded package is deleted (about 50 MB of disk).
- On a phone, tables are cards with two aligned columns; the Gateways page says which line is IPv4 and which IPv6.
- The overview on a wide screen is in columns again; the CPU, memory and disk bars no longer look full.
- Monitoring graphs say the highest value of the chosen period instead of the top of the scale (100%); over 30 days and 1 year it is the highest minute, not the highest hourly average.
- WireGuard with "Own addresses": devices now use IPv6 for sites that have both. The old addresses (`fd…`) were ranked below IPv4, so IPv6 was hardly used. Networks already set up keep their address; to change, choose "Addresses from WAN", save, choose "Own addresses" again, then scan the QR codes again.
- Two features can no longer take the same addresses (interfaces, virtual IPs, WireGuard, OpenVPN, IPsec, PPPoE server, site-to-site); the message names the one that holds them. IPv6 networks made automatically skip those in use.
- The ping time (Overview and Gateways) says where it goes, for example "to DNS Google"; an "i" lists the pinged addresses, that the time applies to those servers only, and where to change them.
- Backups now carry the vouchers of the captive portal. Loading an older backup or history entry is not refused because of addresses that the older version allowed to clash.
- Pressing Apply twice no longer shows "an earlier change is still waiting to be confirmed": the button is off while applying.

## 0.22.5 (31 December 2026)

**Added**
- A **?** on each page of the admin page opens the matching section of the guide on the website.
- The Updates page says that Ubuntu installs security fixes by itself, and has a switch to install the other updates too (off by default, not recommended).
- **Sync between places**: one machine is the source, others fetch the chosen parts (rules marked as shared, aliases, schedules, DNS names, block lists, users, port forwards, bandwidth, DHCP, LAN addresses); each part by itself or after you looked; own entries stay; you choose which network is which, and are asked about duplicate rules.
- General settings: **Only these addresses may administer** (SSH and the web page); changing a LAN network that the list does not have is asked about.
- A firewall rule takes a MAC address as its source.
- A LAN/VLAN machine probing the firewall is shut out of it for 15 minutes (DHCP, DNS and the Internet go on).
- A port with VLANs shows the traffic of its own interface, with the whole port below.
- The firewall log can be filtered by destination IP.

**Changed**
- High availability: the shared password is gone; the two machines are **paired by code** and keys of their own (TLS 1.3, port 3781 on the link). **A running pair has to be paired once after the update.**
- High availability: when the secondary was changed, the primary stops copying and says so instead of overwriting it; what is replaced is kept in History.
- High availability: direction of copying (one way by default, nothing taken from the secondary); both ways you may keep either side or merge, and are asked about what cannot be decided.
- With one WAN the monitored addresses are pinged every 5 seconds (was every second), down after 30 seconds. With 2 or more WANs as before.
- Rules changed from outside are put back after about a second (was up to a minute); the incident names the program, PID and user if still running.
- Device map: new pictures of the Internet and the firewall.
- The name of the Management type says that its devices may sign in to the firewall.

**Fixed**
- Removing AiSense left the firewall table that counts traffic per device.
- Installing while Ubuntu was updating itself failed with "installing packages failed": the installer now waits.
- The installer uses the packages that come with AiSense first, without asking the Internet; errors are shown on the screen.
- Signed out on a page with a graph, the sign-in form flickered and no password could be typed.
- The intrusion detection plugin (Suricata) with blocking on could shorten a block that stood (for example 7 days to 15 minutes).
- Removing AiSense left its SSH settings in force (even with everything deleted), plugin data and a file of Unbound.
- Import from pfSense: the report no longer lists SNMP as not imported when it was.
- Removing AiSense stopped halfway on a machine that had had SNMP on.
- Sites and apps shows a mark for Tuya.
- Installing again after removal with the settings kept failed, or dropped VLANs, bridges and added interfaces: with all cards present everything is now kept.
- `--purge` also deletes earlier settings moved aside to `.old-*`.
- High availability: a draft on the secondary that was not applied is no longer lost when the primary copies.

## 0.22.4 (30 December 2026)

**Security**
- A certificate or key of OpenVPN that closes its tag is refused; from a crafted backup or imported file it could have added settings that run as root.

**Added**
- Rules and NAT show what AiSense opens, closes and redirects by itself, read only: no door is open that you cannot see.
- Sign-ins over SSH and commands run as root are also written to a file of their own, forced to disk at once.
- Devices that send no name when they get an address (many TVs) are asked for it on the local network, and shown by it.
- Backups take along device names and kinds, blocks and the settings of Sites and apps (not the counts).
- Sites and apps leaves name servers out.
- A device with private DNS is recognised too, from the site name its HTTPS connections say (nothing is decrypted).
- A block is for a chosen time (1 hour unless said otherwise) and ends by itself.
- The bell (and email or Telegram) warns when a device sends unusually much or talks to very many addresses without a name.
- A device that talks to bare addresses shows them in the list.
- Sites and apps gathers more of the brands' domains, cdn-apple.com among them.
- Devices are told by their maker too (from the table Ubuntu carries), so Tuya and the like no longer show as wlan0.
- A device can be given a name (whose it is) from the device map or list.
- The device map and list show what each device is (computer, phone, TV, smart device); it can be corrected.
- Sites and apps shows the first and last time and a chart by hour of the day, and can block a site or app for one device at chosen times.
- Sites and apps shows, for each site of a device, the names and IP addresses it talked to.
- Sites and apps lists the brands with a mark first.
- Sites and apps shows well known brands by their marks.
- The device map and table list the busiest devices first.
- New tab Status, Monitoring, Sites and apps: how much data and time each device spends on which sites and apps. Off until you turn it on; only daily sums are kept, for the days you choose.
- Monitoring has a Devices tab: a moving map of who is using the line now, the connected devices with their speed and today's total, and the past 31 days of each.
- Before the first question each user reads what the AI assistant sends and can do, and agrees; it can be read again from the assistant page. Addresses that hold a token are no longer sent.
- Monitoring shows what the disk holds, part by part, and can delete downloaded update packages.
- The SSH page lists every key found in the accounts of Ubuntu. You accept them by hand, one at a time; from then on only keys in the AiSense list are accepted, and a key added behind its back is shown as refused.
- A warning (bell, Overview, notifications) tells of SSH keys that AiSense does not manage, and each can be removed from Ubuntu on the SSH page.

**Changed**
- SSH is greeted once in ten minutes instead of every half minute to see that it answers: each greeting was written to disk.
- SSH is now a tab of General settings instead of a menu item of its own.
- The log of DNS and DHCP is kept in memory and saved to disk once an hour and at shutdown: much less writing to the SSD.
- Device map: a line moves from 1 Kbit/s on (before: 8 Kbit/s).
- Sites and apps: a clearer list for each device (names and addresses only under Details); the browser tab names the page in full.
- Device map: a turning blue globe and a firewall with a live flame that stay in the middle of the screen; its wall blinks red while the bell rings.

**Fixed**
- Tapping a minute of the attack chart shows which addresses were blocked in it, why, and what kind of packets were stopped.
- "Clear all logs" and deleting downloaded packages say what is lost before doing it.
- Updating Ubuntu from the page no longer leaves the downloaded packages on the disk.
- "Clear all logs" also empties the text logs in /var/log, crash reports and AiSense's own log files, not only the journal and the firewall log.
- With SSH turned off the SSH page no longer hides the box that turns it on again.

## 0.22.3 (29 December 2026)

**Added**
- ARM64 machines can install: one package holds programs for Intel/AMD and ARM 64-bit, and installing and updating pick the right one. Not yet tried on real ARM hardware.
- The VPN server address may be left empty: the Dynamic DNS name or the WAN address is used, so no domain name is needed.
- Point at (or tap) a minute of the attack chart to see what was attacking.
- General settings has a "Save power" box for the processor, ticked as before.
- IPsec hands phones and computers IPv6 addresses too.
- OpenVPN can ask each user for a password besides their file, checked by the firewall.
- OpenVPN carries IPv6 too, in the same tunnel, with the same choices per user as WireGuard.
- The network of a VPN is filled in for you with one no internal network uses.
- WireGuard has a second address to connect to, over IPv6, chosen per device.
- A network with DHCP can reach the DNS server, and with the time server on the time, without a rule; rules that block them still do.
- Dynamic DNS keeps IPv6 names too: the firewall itself or a server in a LAN, whose address follows the provider's prefix.
- WireGuard carries IPv6 too: one choice, own addresses or some from the prefix of WAN, and per device both families, IPv4 only or IPv6 only. Addresses from a pfSense import are kept.

**Fixed**
- The 0.22.2 download lacked the Ubuntu packages AiSense needs, so it could not be installed on a new machine without Internet; they are included again.
- Looking whether the SSH server answers left an error in the system log every time.
- The problem report hides the user name of whoever signed in to the web page.
- Red "blocked" labels were drawn with their sign above the text.
- The bar with the Apply button scrolled away; it now stays in view.
- A WireGuard profile with IPv6 only cut off IPv4 on Android phones.
- WireGuard with addresses from WAN assumed a /56 prefix; it now takes the length the provider really gave.
- Dynamic DNS waited up to 5 minutes after Apply or after a new address; it now updates within seconds.
- pfSense import: taking the same file in a second time lost interfaces and rules and doubled floating rules; connection limits of a rule were dropped without saying so.
- The chart and the warnings of the attack protection were emptied by every restart or update of AiSense.
- Questions from devices asking over an IPv6 link-local address were still all written to disk; only blocked names are now.
- pfSense import: bridge ports and LAGG ports are offered unused cards, a tunnel is no longer offered a card, PPPoE over a VLAN of a LAGG comes across, and a tunnel carrying IPv6 is reported as not imported.
- Ports that are switched off no longer show in the menu; switch them on from Assignments.
- Installing without Internet failed on a clean Ubuntu: the bundled packages are now installed directly.
- A VLAN on a card with no role was refused on new installations.
- pfSense import: two VLANs on one card, a parent port without an address, ping rules, "not" in rules, 1:1 NAT without its virtual IP, a LAN with a router behind it taken as WAN, pfSense's own gateway names in groups, and the other names of a DNS host.
- A LAN without a DHCP server now gets DNS as well.
- The gateway of the provider was always shown as not answering.
- The DHCP range follows a LAN to its new address, and the page says where to open it to keep the change.
- Before an address changes, AiSense refuses a network another interface uses and an address another device already has.
- The source of a rule stays "this interface's network" when another interface is chosen.
- Giving a role to a port that carries a VLAN no longer renames the port, which took the WAN down.

**Changed**
- The problem report shows a repeated line once, with how often it came; the report about block lists holds only what the lists blocked.
- Devices asking for a local name that does not exist (such as "unifi") no longer fill the system log.
- Fixing the IP of a machine offers name, IP and MAC, with what it has now as the default.
- The firewall log is no longer written to the system journal: it has a plain file of its own, which writes far less to the disk. How often it is written is a setting (every 5 seconds). What was logged before is taken over.
- The system log is kept in small files, which writes far less to the disk.
- The firewall measures the traffic of the overview graph itself: no holes, and it is there as soon as the page opens.
- The bars of Attack protection are coloured by how serious the minute was.
- The bars of the block list overview go from green to red with the number of hits.
- Line graphs are drawn as smooth curves over a fading colour, with a break where nothing was measured.
- Blocks of the overview are moved by holding their title; the handle in the middle is gone.
- The groups of the menu start folded; one is open at a time, and it is remembered.
- The downloaded VPN file is named after the person or device.
- Who is connected to WireGuard, OpenVPN and IPsec moved to Status, VPN; long lists have a search box.
- The ARP / NDP table shows the name of each machine and is in the order of the addresses.
- Every block of the overview, can be placed beside or under any other; long values are cut short rather than wrapped.
- The traffic graph of the overview fills its block, whatever size it is given.
- Interface status shows what an SFP module measures.
- The blocks of the overview can be given a width and a height of one's own.
- A LAN port without an address may be on a card that carries VLANs, for example to reach and watch an SFP module.
- The list of DHCP leases blocks a machine by MAC address or by IP address.
- The blocks of the overview can be dragged into another order, and take the width there is.
- Interfaces that are off are no longer listed in the rule tabs, DHCP and the choices of rules and NAT.
- A refused machine is cut off by its MAC address, not only denied an IP; a LAN can also block every machine without a fixed address, whatever IP it types in.
- Rules and port forwards can limit connections: all together, per address, and new ones a minute; taken over from pfSense.
- DHCP can refuse chosen MAC addresses, or answer only machines with a fixed address; a button on the lease list; both come across from pfSense.
- Updates page: the buttons are above the list of packages, which scrolls; each Check now redraws only its own panel.
- Rules can say "everything but" for the source and the destination.
- A port that is switched on shows up and its link comes up, with or without an address.
- A new VLAN is named as pfSense names it: card.number (enp5s0f0.20).
- Ports keep the names the machine gives them (enp1s0, enp5s0f0…); WAN, LAN and the others are names on top. Older installations show these names too.
- Interface status shows IPv4 and IPv6 apart. It and the overview list only ports that are in use.
- Device traffic: one line for each device (by MAC address), IPv4 and IPv6 apart, a list that scrolls and a box to search it.
- DHCP leases: address first, in order of address, with search, whether the machine is there now, the last known name, and a name of your own for a fixed address.
- The disk figure on the overview no longer counts what Linux reserves as used, nor the swap file.
- The gateway list shows the provider's address for PPPoE, and says which line is IPv4 or IPv6.
- The overview lets you choose which sections and ports to show (kept in the browser).
- The interface page shows temperature and light levels of an SFP module.
- Outbound NAT can lead out of a local interface as well, to reach a modem or SFP module behind it.
- Only WAN and LAN are set up at installation. Ports without a configuration are switched off.
- The installer no longer asks to update Ubuntu, and installs without Internet: the packages a new machine lacks come with it.
- Removing AiSense asks whether to delete settings and accounts; installing again asks whether to use earlier ones.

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

**Testing**
- Let's Encrypt and UPS are tested on virtual machines.
