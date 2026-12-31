# Network cards and interfaces

[All features](../FEATURES.md) · [Tiếng Việt](interfaces.vi.md)

**Menu:** Interfaces, Assignments; then one page per interface.

## Assigning cards
- Choose which card is WAN, LAN and so on, trade two cards, add or remove interfaces. A change is undone unless you confirm it after Apply.
- Cards are recognised by their MAC address, so moving one to another slot does not mix up WAN and LAN. At least two cards are needed.
- Ports keep the names of the machine (enp1s0…); WAN and LAN are names put on top. New VLANs are named card.tag, as on pfSense.
- A port that is off is left out of menus and lists; switch it on again under Assignments.
- The status of a port shows temperature and light level of an SFP module.
- A management interface (optional) keeps SSH and the web page reachable and is never the way to the Internet.

## Kinds of connection
- WAN: DHCP, static address or PPPoE. LAN: static address.
- Per interface: enable, MAC address (for providers that only accept a registered device), MTU, MSS, blocking of private and bogon sources.
- PPPoE uses MTU 1492; 1500 works where the provider supports RFC 4638. A dropped connection is dialled again by itself.

## Ports built from cards
Tabs on the assignment page:
- **Interface groups:** one rule for several interfaces.
- **Wireless:** see [Wi-Fi](wifi.md).
- **VLANs:** tagged networks, with 802.1p priority.
- **PPPs:** PPPoE on a card or a VLAN.
- **Bridges:** several cards as one LAN.
- **LAGGs:** several cables to one switch as a single link: failover, LACP (combined bandwidth) or load balance.
- **GREs / GIFs:** tunnels to another router. They do not encrypt.

## Choosing the type of a port

|Connected to the port|Type|DHCP Server|Rules|
|---|---|---|---|
|The Internet line|WAN|No|Nothing to add|
|People's machines, your Wi-Fi|LAN or VLAN|On|Pass what is needed|
|Guests, cameras, devices you do not trust|A LAN or VLAN of their own|On|Internet only, block the other networks|
|SFP module, provider modem (only to see its page)|LAN, a fixed address in the device's network|**No**|**None**|
|The administrator's own machine|Management|As needed|Devices here may sign in to the firewall and are not shut out for probing|
- A new LAN without rules says on its tab that every new connection from it is blocked. For an SFP module or modem, leave it so. The automatic **icmpv6** line stays because IPv6 needs it.
- Apply, try the Internet, then press **Keep**, above all when the port also carries the VLAN of the WAN.

## A port to an SFP module or provider modem

- The in/out numbers of a port count **every frame**, also those of a WAN VLAN on that port and packets that are then dropped. Moving numbers do not mean the device sends to the Internet.
- Firewall rules cannot control what a module sends by itself into the provider's fibre: that never passes the firewall.
