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
