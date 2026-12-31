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
- **Rule check:** every minute the rules are compared; changes from outside are restored and reported. It cannot stop someone who already has root.
- A bad Ubuntu update is rolled back, offline too. If no rules can be loaded, WAN stays off instead of open.
