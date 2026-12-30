# OSPF & BGP

Runs FRR (from Ubuntu) to exchange routes with other routers.

- **OSPF**: choose the networks to speak on (none chosen: the `lan*` cards). Set the same area and password as on the other routers.
- **BGP**: give your AS number, the neighbours (`address AS`, separated by commas) and the networks to announce.

The plugin lets OSPF in on the chosen cards and BGP from the named neighbours. Traffic through the firewall is still decided by your firewall rules: a rule that names "LAN net" does not cover networks learned from other routers, add their networks.

For BGP, routes are exchanged without route maps: only the networks you list are announced, everything a neighbour announces is accepted. Name only neighbours you trust.
