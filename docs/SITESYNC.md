# Sync between places (two offices)

[README](../README.md) · [Tiếng Việt](SITESYNC.vi.md)
**Menu:** System, Sync between places

For when the firewall in office 2 should be like office 1 in **some things**, while WAN, VPNs and routing stay each place's own. Office 1 is the **source**, office 2 **fetches**. Nothing flows back. One source can serve several places. For two machines side by side use **High availability (HA)**.

## Setting up
1. Join the two places with a [site-to-site tunnel](features/wireguard.md) (recommended). Without one you have to add a rule on the source's WAN for port **3782**, from office 2's address only.
2. On office 2 open this page and copy **Code of this machine**.
3. On office 1: **This machine** = **Is the source**, add a line under **Places that may fetch**: `office2 = the-code`. Apply. Copy office 1's **Code of this machine**.
4. On office 2: **This machine** = **Fetches from a source**, enter office 1's address and code, choose for each part how to take it. Apply.
5. For a rule to be shared: edit it on office 1 and tick **For other places**.

## Each part has one of three settings
|Setting|What office 2 does|
|---|---|
|**Do not take**|Keeps its own|
|**After I look at it**|Shows what would be added, changed and removed. Untick what you do not want, press **Put into the draft**, look and **Apply**|
|**By itself**|Fetches and applies on its own, checking once a minute|
- Where **both sides changed** an entry you are **asked**, also for a part set to by itself.
- Before changing anything office 2 keeps a copy of its settings in History.
- Accounts do not go through the draft: they count as soon as you agree (or by themselves).

## What can be taken
|Part|Note|
|---|---|
|Rules marked "For other places"|Placed **above** office 2's own rules. Aliases and schedules they use come along|
|Aliases, schedules, DNS names, block lists|Entry by entry|
|Users and authentication servers|Office 2's main admin account is left alone|
|Port forwards, outbound NAT, bandwidth|Target addresses move into office 2's network. 1:1 NAT is not copied|
|DHCP server|Ranges and fixed addresses move into office 2's network: the source hands out `192.168.5.100–200`, office 2 on `192.168.7.x` gets `192.168.7.100–200`|
|LAN and VLAN addresses|Office 2 takes the source's address|
**Which network is which:** after the first fetch the page lists the networks of the source. Those with the same name are chosen already (the first LAN for the first LAN); for the others you choose a network here, or **Do not take**. Until then the rules, DHCP and address of that network are not copied, and are listed as left out. A choice counts after Apply. When a LAN address changes here, the DHCP served on it moves with it. A source that is an HA pair sends the shared address.

**Duplicate rules:** when a rule (or port forward) made here is the same as one of the source, or covers the same traffic and decides otherwise, you are asked: keep the one here, or put the source's in its place. A part set to **By itself** asks too. **Merge** on the HA page does the same.

> IP addresses written into rules and aliases are copied **as they are**, not moved into the networks here (you may mean a machine at the head office). For a rule that is right at both places, use "network of LAN" or "address of the card" instead of numbers.

> **LAN addresses**: two places joined by VPN with the same network cannot see each other, so this is left out when the source or a tunnel uses that network. When the LAN address changes you have to open the admin page at the new address. Keep it on **After I look at it**.

- Not copied: WAN, PPPoE, VPNs and their keys, routing and gateways, Dynamic DNS, host name, admin settings.

## Office 2's own entries
- Entries made on office 2 **stay**. Entries of the source are added, changed and removed with it.
- An entry from the source that you changed on office 2 keeps your change; when the source changes it too, you are asked.
- What you untick, or answer to keep, is not offered again until the source changes it.
- What has no place on office 2 (a rule of an interface it does not have, a network too small) is listed under **Left out, it does not fit here**.

## Security
- Each machine has a key of its own; the code is its fingerprint, and knowing it gives nothing away. TLS 1.3, each checks the other.
- The source answers only the machines on its list, and only with the parts above.
> Office 2 trusts the source: for a part set to **By itself**, whoever takes over the source can change that part on office 2 (adding accounts included). Keep rules, port forwards and users on **After I look at it**.
