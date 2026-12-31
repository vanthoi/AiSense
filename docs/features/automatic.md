# AiSense does the hard part

[All features](../FEATURES.md) · [Tiếng Việt](automatic.vi.md)

## Why so little setup is still safe
With AiSense you just **turn on what you need** (DHCP, an open port, a VPN device). The firewall rules, NAT and service settings that go with it are made by **fixed rules** of the program, **all shown for you to see**, and taken away when you turn it off.

- **Fixed rules in the code, no AI deciding.** The same configuration always gives the same nftables ruleset. No AI runs in the firewall; without an API key everything else works in full.
- **Blocked by default.** Connections to the firewall and through it are dropped unless something allows them. A new install has one rule: the LAN may go anywhere. An interface added later has none, so it reaches nothing yet.
- **Only what a function needs is opened**, on its interface and port; turn the function off and the opening goes with it.
- **No hidden doors.** The **Rules** and **NAT** pages show all that AiSense opens, blocks and redirects by itself, with the function behind it. The list is read from the running ruleset, not from the settings.
- **The AI is an optional assistant:** it drafts a proposal, you read it and press Apply.

|To check for yourself|Where|
|---|---|
|The whole ruleset in force|Diagnostics › Network tables › Running rules|
|What AiSense added|Firewall › Rules, NAT (automatic rules)|
|Changes made from outside|Diagnostics › Rule check|
|What the program does inside|[Open source code](https://github.com/vanthoi/AiSense)|

> **Note:** The code was written with the help of an AI and has not been audited by anyone independent. That is why the code and the ruleset are open for you to check.

## Rules and NAT made automatically

|You do|AiSense does|
|---|---|
|Install|Block by default; block private and bogon sources on WAN; NAT the LAN machines out|
|Have a management or LAN interface|Anti-lockout rule for SSH and the web page there; admin page on WAN stays closed|
|Turn on DHCP on a LAN|Open DHCP; let LAN machines ask for DNS (when the DNS field is empty)|
|WAN gets its address by DHCP|Take the provider's DHCP and DHCPv6 answers|
|Turn on the time server|Open UDP 123 to the LAN|
|Add a port forward|Pass rule for exactly that machine and port; with NAT reflection ticked, the same for LAN machines|
|Turn on WireGuard, OpenVPN, IPsec|Open the VPN port, routes for devices, NAT where needed, keys and certificates|
|Turn on HA, SNMP, UPnP, IGMP, captive portal|Open just the ports and protocols of that function, on the right network|
|Use IPv6|Let through the ICMPv6 packets without which IPv6 fails|
|Use PPPoE or a VPN|Adjust MSS so sites do not hang on oversized packets|
|Turn an interface off|Cut all traffic on it, open connections too|

- Your block rules are still read before the openings for DNS and time.
- Answers to an allowed connection pass by themselves: no return rules.
- Invalid packets are dropped.

> **Note:** A new block rule does not end connections that are already open; they end when closed. A scheduled rule whose blocking time starts does end them.

## Protection that is already on
With nothing configured, attack protection runs on WAN with these defaults, adjustable under Firewall › Attack protection.

|Sign|Default|What happens|
|---|---|---|
|Many closed ports tried|more than 10 a minute|Blocked 60 minutes|
|Many SSH connections|more than 6 a minute from WAN|Blocked 60 minutes|
|Coming back|2nd, 3rd, 4th time on|Blocked 6 hours, 24 hours, 7 days|
|LAN machine guessing passwords|5 wrong|No SSH or admin page for 15 minutes, Internet stays|
|Forwarded ports|300 new a minute and 200 open per address; 300 new a second in all|The excess is dropped|
|Ping flood|more than 10 a second|The excess is dropped|

- Over IPv6 an outside attacker counts as its whole /64.
- Only connections opened from outside count, so a faked address (say, of a DNS server) cannot make the firewall block it.
- Blocked addresses stay blocked when rules are loaded again.

## Blocked addresses are stopped at the door
The block lists of attack protection come **first**, before port forwards and before all your rules. A blocked packet is dropped at once, with no further rules, limit counting or inspection spent on it.

- Packets from a blocked address are **dropped**, also of connections it opened earlier.
- Your pass rules and port forwards do **not** let a blocked address in.
- Only the direction opened from outside counts: answers to connections your network opened are not stopped.
- Blocked by level: 60 minutes the first time, then 6 hours, 24 hours and 7 days; it ends by itself. Adjust under Firewall › Attack protection.
- Addresses under **Never block** are left alone.
- One list for all WANs: after a switch to the backup line the same addresses stay blocked.

## When one Internet line fails, it switches

- AiSense does not only look at the cable: it **keeps pinging** monitor addresses through each WAN (by default 1.1.1.1, 8.8.8.8 and their IPv6 peers), so a line with link and address but no Internet is noticed.
- By default 6 seconds without an answer means down; limits for packet loss and latency can drop a poor line too.
- When the line returns it is taken back, but only once clearly good, so it does not flap.
- If no line answers, one is still kept: perhaps only the monitor addresses are at fault.
- New connections take the new line at once; programs connected over the failed one may have to reconnect.

> **Note:** Needs at least two WANs. Try it by pulling the main cable at a quiet time.

## Safety nets for mistakes and faults

- **Checked before loading:** bad settings are refused, as is a network another port uses or an address another device holds.
- **Loaded in one piece:** the ruleset enters the kernel at once and is read back to see nothing is missing or left over.
- **Not confirmed, it goes back** (60 seconds, 180 when addresses or PPPoE change).
- **At boot** the rules load before the network. If none can be loaded, WAN is kept off and only the inside can administer.
- Rules changed from outside are undone and reported (from 0.22.5 almost at once, naming the program); the running rules and the boot file are also compared **every minute**.
- **A failed update** (AiSense or Ubuntu) goes back.
- **A settings file damaged by a power cut** is restored at start.
- **A disk 90% full** is cleared of old logs and downloaded packages, never settings or backups.
- **Passwords and keys** are encrypted on disk; the web server runs as a user without root.

> **Note:** **Limits to know.** (1) Going back does not cut connections opened during the trial: if a rule opened too much, what came in by it stays until it closes; restart the machine to cut it at once. (2) If someone deletes the whole rule table, AiSense loads the rules again but the temporary blocks of that moment are lost; an address that attacks again is blocked again. (3) Someone with root on the machine can still stop AiSense: guard the password, SSH keys and sudo rights.
