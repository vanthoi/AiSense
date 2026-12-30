#!/usr/bin/env bash
# IPv6 on the LAN, DHCPv6 and both relays with a real dnsmasq on each side.
# systemd-networkd does not run here, so addresses it would set are set by hand.
LAN2=1
. "$(dirname "$0")/lib.sh"
sysctl -qw net.ipv6.conf.all.forwarding=1
ip addr add 2001:db8:f::2/64 dev wan0 nodad; $I ip addr add 2001:db8:f::9/64 dev eth0 nodad
$I ip route add 2001:db8:1::/64 via 2001:db8:f::2
(cd "$W/www"; exec $I python3 -m http.server 8066 --bind 2001:db8:f::9) >"$W/inet6.log" 2>&1 &
(cd "$W/www"; exec $L python3 -m http.server 8067 --bind ::) >/dev/null 2>&1 &
apply() { api POST apply && api POST confirm; }
$L sysctl -qw net.ipv6.conf.eth0.accept_ra=1
lan() { ip -6 addr flush dev lan0 scope global; ip addr add "$1" dev lan0 nodad; }
fresh() { $L ip -6 addr flush dev eth0 scope global; $L ip -6 route flush default 2>/dev/null || true; }
has() { for _ in $(seq 40); do $L ip -6 addr show dev eth0 -tentative | grep -q "inet6 $1" && return; sleep 0.25; done; return 1; }
probe() { $L python3 test/dhcp6_probe.py eth0 "${1:-4}" > "$W/probe"; cat "$W/probe"; }
W6="c['interfaces'][0]" L6="c['interfaces'][1]"
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
# WAN of this test is set up by hand; IPv6 needs it managed.
put "$W6.update(mode='static',address='203.0.113.2/24',gateway='203.0.113.9')" >/dev/null; apply >/dev/null

echo "-- IPv6 settings"
no "IPv6 is off by default"                  sh -c "nft list ruleset | grep -q 'dport 547'"
no "LAN cannot follow a WAN without a prefix" put "$L6['ipv6']=dict(mode='track',give='slaac')"
no "IPv4 address refused"                    put "$L6['ipv6']=dict(mode='static',address='10.0.0.1/24')"
no "range with a network part refused"       put "$L6['ipv6']=dict(mode='static',address='2001:db8:1::1/64',give='dhcp',start='2001::1',end='::2')"
no "text cannot get into the files"          put "$L6['ipv6']=dict(mode='static',address='2001:db8:1::1/64\n',give='slaac')"
no "same network twice refused"              put "$W6['ipv6']=dict(mode='static',address='2001:db8:1::5/64'); $L6['ipv6']=dict(mode='static',address='2001:db8:1::1/64')"

echo "-- machines make their own address"
ok "saved"                                   put "$W6['ipv6']=dict(mode='static',address='2001:db8:f::2/64',gateway='2001:db8:f::9'); $L6['ipv6']=dict(mode='static',address='2001:db8:1::1/64',give='slaac')"
lan 2001:db8:1::1/64; fresh; ok "apply"      apply
ok "netplan gets both addresses"             grep -q 'addresses: \["192.168.1.1/24", "2001:db8:1::1/64"\]' "$W/netplan.yaml"
ok "machine has an address"                  has 2001:db8:1:
ok "and a router"                            sh -c "$L ip -6 route show default | grep -q fe80"
ok "reaches the Internet over IPv6"          $L $C "http://[2001:db8:f::9]:8066/"
no "with its own address, no NAT"            grep -q '^2001:db8:f::2 ' "$W/inet6.log"
A=$($L ip -6 -o addr show dev eth0 scope global | awk '{print $4}' | cut -d/ -f1 | head -1)
no "Internet cannot reach the machine"       $I $C "http://[$A]:8067/"
no "nor the admin page"                      $I $C "https://[2001:db8:1::1]:8443/"
ok "LAN reaches the admin page over IPv6"    $L $C "https://[2001:db8:1::1]:8443/"
ok "DNS server answers over IPv6"            $L python3 -c "import socket; socket.create_connection(('2001:db8:1::1',53),2)"
probe >/dev/null
ok "machines are told where DNS is"          grep -q '^RA managed=0 other=1 router=1 .*auto=1.*dns=fe80:' "$W/probe"
R=$(ip -6 -o addr show dev lan0 scope link | awk '{print $4}' | cut -d/ -f1)
ok "which answers them"                      $L python3 -c "import socket; s=socket.create_connection(('$R%eth0',53),2); assert s.getsockname()[0].startswith('fe80')"
no "but nothing else is open that way"      $L python3 -c "import socket; socket.create_connection(('$R%eth0',8066),2)"

echo "-- new prefix from the provider"
lan 2001:db8:2::1/64
ok "machines follow it"                      has 2001:db8:2:

echo "-- addresses from the DHCPv6 server"
lan 2001:db8:1::1/64
put "$L6['ipv6'].update(give='dhcp',start='::1000',end='::1fff',lease='1h')" >/dev/null; apply >/dev/null; probe >/dev/null
ok "gives an address from the range"         grep -q '^DHCPv6 address=2001:db8:1::1[0-9a-f][0-9a-f][0-9a-f] dns=2001:db8:1::1' "$W/probe"
ok "machines may not make their own"         sh -c "grep -q '^RA managed=1.*prefix=2001:db8:1::/64 auto=0' $W/probe"
ok "no DHCPv6 toward WAN"                    sh -c "! $I python3 test/dhcp6_probe.py eth0 3 | grep ."
put "$L6['ipv6'].update(give='both')" >/dev/null; apply >/dev/null; probe >/dev/null
ok "both ways at once"                       sh -c "grep -q '^DHCPv6 address=2001:db8:1::1' $W/probe && grep -q '^RA managed=1.*auto=1' $W/probe"

echo "-- router advertisement by itself"
ra() { put "$L6['ipv6'].update(server=False,ra=$1)" >/dev/null; apply >/dev/null; probe "${2:-4}" >/dev/null; }
ok "settings of 0.10.0 were converted"       sh -c "grep -q '\"mode\": \"assisted\"' $W/config.json && ! grep -q '\"give\"' $W/config.json"
no "server without Managed or Assisted refused" put "$L6['ipv6']['ra']=dict(mode='unmanaged')"
ra "dict(mode='unmanaged')"
ok "unmanaged: no DHCPv6 at all"             sh -c "grep -q '^RA managed=0 other=0 router=1.*auto=1' $W/probe && ! grep -q ^DHCPv6 $W/probe"
ra "dict(mode='stateless',priority='high',interval=30,lifetime=90,dns=['2606:4700:4700::1111','2001:4860:4860::8888'])"
ok "own DNS servers"                         grep -q '^RA managed=0 other=1 .*dns=2606:4700:4700::1111,2001:4860:4860::8888' "$W/probe"
ok "priority and lifetime"                   grep -q ' priority=high lifetime=90' "$W/probe"
ra "dict(mode='router',priority='low')" 2
ok "router only is left to networkd"         sh -c "grep -q '^Managed=no' $W/networkd/10-netplan-lan0.network.d/aisense.conf && grep -q ^RouterPreference=low $W/networkd/10-netplan-lan0.network.d/aisense.conf && ! grep -q constructor $W/dnsmasq.conf"
ra "{}" 3
no "off: silence"                            grep . "$W/probe"

echo "-- one address for all"
lan fd12:3456:789a:1::1/64; fresh
put "$W6['ipv6']['nat']=True; $L6['ipv6']=dict(mode='static',address='fd12:3456:789a:1::1/64',give='slaac')" >/dev/null; apply >/dev/null
has fd12: || true; : > "$W/inet6.log"
ok "private IPv6 network reaches the Internet" $L $C "http://[2001:db8:f::9]:8066/"
ok "behind the address of WAN"               grep -q '^2001:db8:f::2 ' "$W/inet6.log"
b=$(n); api POST audit >/dev/null; ok "no false alarm" test "$(n)" = "$b"

echo "-- relay"
# A second LAN keeps using AiSense's own servers, on the same ports.
ip addr add 2001:db8:2::1/64 dev lan1 nodad
$I ip route add 2001:db8:7::/64 via 2001:db8:f::2
TWO="c['interfaces'][2].update(dhcp=dict(enabled=True,start='192.168.2.100',end='192.168.2.120',lease='1h',static=[]),ipv6=dict(mode='static',address='2001:db8:2::1/64',server=True,start='::1000',end='::1fff',ra=dict(mode='assisted')))"
lan 2001:db8:1::1/64
no "relay beside our own server refused"     put "c['relay']=dict(enabled=True,interfaces=['lan'],servers=['203.0.113.9'])"
no "server in the same network refused"      put "$L6['dhcp']['enabled']=False; c['relay']=dict(enabled=True,interfaces=['lan'],servers=['192.168.1.9'])"
ok "both relays saved"                       put "$L6['dhcp']['enabled']=False; $W6['block_private']=False; $TWO; $L6['ipv6']=dict(mode='static',address='2001:db8:1::1/64',ra=dict(mode='managed')); c['relay']=dict(enabled=True,agent_id=True,interfaces=['lan'],servers=['203.0.113.9']); c['relay6']=dict(enabled=True,agent_id=True,interfaces=['lan'],servers=['2001:db8:f::9'])"
ok "apply"                                   apply
printf 'port=0\nbind-dynamic\ninterface=eth0\ndhcp-circuitid=set:rel,lan0\ndhcp-remoteid=set:fw,aisense\ndhcp-range=tag:rel,tag:fw,192.168.1.150,192.168.1.160,255.255.255.0,1h\n' > "$W/far.conf"
$I dnsmasq -C "$W/far.conf" --user=root --group= --pid-file="$W/far.pid" --dhcp-leasefile="$W/far.leases"
$I python3 test/isp6.py eth0 2001:db8:1::7001 > "$W/isp6.log" &
for _ in $(seq 40); do [ "$(grep -c "requests from LAN go to" "$W/serve.log")" = 2 ] && break; sleep 0.1; done
ok "client gets an address by its circuit ID" $L python3 test/dhcp_probe.py eth0 192.168.1.150 192.168.1.160
probe >/dev/null
ok "over IPv6 too"                           sh -c "grep -q '^DHCPv6 address=2001:db8:1::7001' $W/probe && grep -q 'relayed for link 2001:db8:1::1' $W/isp6.log"
ok "and the server learns card and machine"     sh -c "grep -q 'from interface lan0' $W/isp6.log && grep -q 'from machine' $W/isp6.log"
ok "the other LAN: DHCP by AiSense"            sh -c "$L2 python3 test/dhcp_probe.py eth0 192.168.2.100 192.168.2.120 > $W/p2 2>&1"
ok "the other LAN: DHCPv6 by AiSense"          sh -c "$L2 python3 test/dhcp6_probe.py eth0 4 | grep -q '^DHCPv6 address=2001:db8:2::1'"
ok "dnsmasq keeps out of the relayed LAN"      grep -q '^no-dhcpv6-interface=lan0' "$W/dnsmasq.conf"
no "Managed on a LAN that follows WAN refused"  put "$W6['ipv6']=dict(mode='dhcp'); $L6['ipv6']=dict(mode='track',ra=dict(mode='managed'))"
ok "Assisted accepted"                         put "$W6['mode']='dhcp'; $W6['ipv6']=dict(mode='dhcp',no_hint=True,wait_ra=True); $L6['ipv6']=dict(mode='track',ra=dict(mode='assisted'))"
put "$W6['mode']='external'; $W6['ipv6']={}; $L6['ipv6']=dict(mode='static',address='2001:db8:7::1/64',ra=dict(mode='managed'))" >/dev/null; lan 2001:db8:7::1/64; apply >/dev/null
for _ in $(seq 40); do grep -q "as 2001:db8:7::1" "$W/serve.log" && break; sleep 0.1; done; probe >/dev/null
ok "the relay follows a new address"           grep -q 'relayed for link 2001:db8:7::1' "$W/isp6.log"
ok "networkd announces the router"           grep -q 'Managed=yes' "$W/networkd/10-netplan-lan0.network.d/aisense.conf"

echo "-- off again"
put "c['relay']={}; c['relay6']={}; $W6['ipv6']={}; $L6['ipv6']={}; $L6['dhcp']['enabled']=True; c['interfaces'][2]['dhcp']['enabled']=False; c['interfaces'][2]['ipv6']={}" >/dev/null; apply >/dev/null
no "no trace in the files"                   sh -c "grep -rqi --exclude=90-aisense-idle.network 'relay\|no-dhcp\|ra-\|enable-ra\|ipv6\|dhcp6' $W/dnsmasq.conf $W/netplan.yaml $W/networkd"
ok "IPv4 DHCP is back"                       $L python3 test/dhcp_probe.py eth0 192.168.1.100 192.168.1.200

[ $fails = 0 ] || { echo "$fails failed"; cat "$W/serve.log" "$W/p2" "$W/probe" "$W/dnsmasq.conf"; exit 1; }
echo "All IPv6 checks passed"
