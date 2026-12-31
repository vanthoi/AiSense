# How AiSense protects itself

[All features](../FEATURES.md) · [Tiếng Việt](security.vi.md)

**Menu:** System, General settings (tab SSH); Diagnostics, Rule check.

- Admin page over HTTPS on port 8443; administration from WAN is closed unless you open it.
- The web server runs as a user without rights; the part that changes the firewall is reached only through a local socket and checks every request.
- Sign-in limits; passwords stored hashed, keys and provider passwords stored encrypted.
- **SSH:** off, keys only or with passwords, port, keys per account. A change that locks you out is undone.
- **SSH keys:** keys already in the Ubuntu accounts are listed on the SSH page; you accept them one by one by hand, and from then on only listed keys are let in. An unknown key is warned about (bell, Overview, notifications) and can be removed from Ubuntu right there.
- SSH sign-ins and commands run as root are also written to a file of their own, forced to disk at once.
- **Certificate:** self-signed by default, your own, or Let's Encrypt proven by DNS (not tried with a real domain yet).
- **Rule check:** rules changed from outside are restored, with the time and the changed lines recorded and sent if notifications are set up. From 0.22.5 this happens after about a second and names the program (PID, user if still running); the rules are also compared every minute. It cannot stop someone who already has root. Limits: going back does not cut open connections; a deleted table loses temporary blocks; someone with root can still stop AiSense.
- A bad Ubuntu update is rolled back, offline too. If no rules can be loaded, WAN stays off instead of open.

## Less for inside machines to reach

The rule "LAN to anywhere" includes the firewall itself. A company, or a network with guests, should close some:
1. General settings: fill **Only these addresses may administer** (from 0.22.5). Others cannot reach SSH or the web page.
2. Firewall › Rules, LAN tab, add at the top: **Pass** to "this firewall" port 53 (DNS), then **Block** everything to "this firewall". DHCP keeps working.
3. Let Ubuntu install security updates, restart for a new kernel, and update AiSense: fixes of the Go language come with a new AiSense.

> Closing things leaves less to try; it does not prove there is no hole. Put guests on a VLAN of their own.

- **Only one LAN port?** No port of its own is needed: machines on the first LAN reach SSH and the web page, with a DHCP or a fixed address. With the list of administering addresses, give the administrator's machine a **fixed address** first (a leased one can change), or list the whole network. A second LAN or a VLAN needs a pass rule.
- **Changing a LAN network with a list of administering addresses:** add the new network to the list first, then change the IP. The other way round the page asks when you save; if applied anyway, a machine in the new network cannot press Keep and the change is undone.
