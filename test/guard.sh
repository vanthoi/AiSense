#!/usr/bin/env bash
# Attack protection, with real packets. Runs next to e2e.sh.
. "$(dirname "$0")/lib.sh"

api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
put "c['port_forwards'].append(dict(id='f1',enabled=True,interface='wan',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='80',description='web'))" >/dev/null
api POST apply >/dev/null; api POST confirm >/dev/null
$I ip addr add 9.9.9.9/32 dev lo; ip route add 9.9.9.9 via 203.0.113.9

echo "-- attack protection"
for a in 9.9.9.10 9.9.9.11 9.9.9.12 9.9.9.13; do $I ip addr add $a/32 dev lo; ip route add $a via 203.0.113.9; done
cat > "$W/hit.py" <<'P'
import socket,sys,time
src,first,n=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); keep=[]
for i in range(n):  # n connections, to n ports from first on, or all to one port
    s=socket.socket(); s.bind((src,0)); s.setblocking(False); s.connect_ex(("203.0.113.2",first+(i if len(sys.argv)<5 else 0))); keep.append(s)
time.sleep(0.5); good=0
for s in keep:
    try: s.getpeername(); good+=1
    except OSError: pass
print(good)
P
hit() { $I python3 "$W/hit.py" "$@"; }
bans() { api GET protection | python3 -c "import json,sys; print(' '.join(sorted(b['ip'] for b in json.load(sys.stdin)['bans'])))"; }
from() { $I $C --interface "$1" http://203.0.113.2:8080/; }
$L python3 -c "
import socket; s=socket.create_server(('',81),backlog=500); k=[]
while 1: k.append(s.accept())" & 
api POST discard >/dev/null; put "c['port_forwards'].append(dict(id='f9',enabled=True,interface='wan',proto='tcp',src='any',port='8090',target='192.168.1.50',target_port='81',description='')); c['protect']=dict(conn_rate=40,conn_max=15,trusted=['9.9.9.12'])" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null; before=$(n)
no "nonsense limits rejected"                put "c['protect']=dict(scan_ports=1)"
hit 9.9.9.9 2000 8 >/dev/null;               ok "8 closed ports: still welcome"  from 9.9.9.9
for _ in 1 2 3 4; do hit 9.9.9.13 2000 8 >/dev/null; done; ok "same ports again and again: still welcome" from 9.9.9.13
hit 9.9.9.10 2000 40 >/dev/null;             no "port scanner is blocked"        from 9.9.9.10
ok "only the scanner is listed"              test "$(bans)" = 9.9.9.10
ok "others still get in"                     from 9.9.9.9
ok "LAN can still open a page on it"         $L $C http://9.9.9.10/
hit 9.9.9.12 3000 40 >/dev/null;             ok "trusted address is not blocked" from 9.9.9.12
api POST audit >/dev/null;                   ok "no false alarm from the lists"  test "$(n)" = "$before"
put "c['hostname']='fw2'" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
no "still blocked after other changes"       from 9.9.9.10
ok "unblock"                                 api DELETE bans/9.9.9.10
ok "gets in again"                           from 9.9.9.10
ok "block by hand"                           api POST bans -d '{"IP":"9.9.9.10","Minutes":5}'
no "blocked by hand"                         from 9.9.9.10
no "trusted address cannot be blocked"       api POST bans -d '{"IP":"9.9.9.12","Minutes":5}'
no "text cannot get into the rules"          api POST bans -d '{"IP":"1.1.1.1 } ; flush ruleset","Minutes":5}'
online() { $L $C http://203.0.113.9/; }
ok "a LAN device is online"                  online
ok "cut it off"                              api POST quarantine -d '{"IP":"192.168.1.50","Minutes":5}'
no "no Internet for it"                      online
ok "the firewall page still answers it"      $L curl -sk -m 5 -o /dev/null https://192.168.1.1:8443/
put "c['hostname']='fw5'" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
no "still cut off after other changes"       online
no "the router outside cannot be cut off"    api POST quarantine -d '{"IP":"203.0.113.9","Minutes":5}'
mac=$(api GET protection | python3 -c "import json,sys; print(json.load(sys.stdin)['cut'][0]['mac'])")
ok "let it out"                              api DELETE quarantine/$mac
ok "online again"                            online
b=$(n); api POST audit >/dev/null;           ok "no false alarm from a cut off device" test "$(n)" = "$b"
got=$(hit 9.9.9.11 8090 30 same);            ok "open connections are limited ($got of 30)" test "$got" -le 15 -a "$got" -ge 12
sleep 0.5; hit 9.9.9.11 8090 30 same >/dev/null; got=$(hit 9.9.9.11 8090 30 same); ok "too many per minute are refused ($got of 30)" test "$got" -le 3
ok "without affecting others"                from 9.9.9.9
sleep 11; ok "events are counted"            sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/protection | python3 -c 'import json,sys; h=json.load(sys.stdin)[\"hour\"]; sys.exit(not (h[\"g_c_scan\"]>=1 and h[\"g_c_nat\"]>=15 and h[\"g_c_banned\"]>=1))'"
guess() { $L curl -sk -m 5 -X POST https://192.168.1.1:8443/api/login -d "{\"User\":\"admin\",\"Password\":\"$1\"}"; }
$L ip addr add 192.168.1.60/24 dev eth0
(exec python3 -c "
import socket; s=socket.create_server(('',22),backlog=50); k=[]
while 1: k.append(s.accept())") &
sleep 0.3; ssh22() { $L python3 -c "import socket; socket.create_connection(('192.168.1.1',22),1.5,('$1',0))"; }
ok "LAN reaches SSH"                         ssh22 192.168.1.50
for i in 1 2 3 4; do guess "wrong$i" >/dev/null; done; ok "4 wrong passwords: still welcome" sh -c "$(declare -f guess); L='$L'; guess e2e-password | grep -q true"
for i in 1 2 3 4 5; do guess "wrong$i" >/dev/null; done
ok "LAN guesser may not sign in"             sh -c "$(declare -f guess); L='$L'; guess e2e-password | grep -q 'wrong passwords'"
no "nor use SSH"                             ssh22 192.168.1.50
ok "but keeps its Internet"                  $L $C http://203.0.113.9/
ok "another LAN machine is not affected"     ssh22 192.168.1.60
api DELETE bans/192.168.1.50 >/dev/null;     ok "welcome again after unblocking" sh -c "$(declare -f guess); L='$L'; guess e2e-password | grep -q true"
$I ip addr add 192.168.55.5/32 dev lo; ip route add 192.168.55.5 via 203.0.113.9; hit 192.168.55.5 4000 40 >/dev/null
ok "scanner with a private address is caught" sh -c "nft list set $T g_ban_scan | grep -q 192.168.55.5"
put "c['protect']=dict(disabled=True)" >/dev/null; api POST apply >/dev/null
ok "turned off: nobody is blocked"           from 9.9.9.10
api POST rollback >/dev/null

echo "-- the same over IPv6"
sysctl -qw net.ipv6.conf.all.forwarding=1; ip addr add 2001:db8:f::2/64 dev wan0 nodad; ip addr add 2001:db8:1::1/64 dev lan0 nodad
$I ip addr add 2001:db8:f::9/64 dev eth0 nodad; $I ip addr add 2001:db8:f::8/64 dev eth0 nodad; $I ip route add 2001:db8:1::/64 via 2001:db8:f::2
$L ip addr add 2001:db8:1::50/64 dev eth0 nodad; $L ip addr add 2001:db8:1::51/64 dev eth0 nodad; $L ip -6 route add default via 2001:db8:1::1
# Attackers a to e, each with a /64 of its own to take addresses from.
for x in a b c d e; do for k in 1 2 3; do $I ip addr add 2001:db8:$x::$k/128 dev lo nodad; done; ip route add 2001:db8:$x::/64 via 2001:db8:f::9; done
cat > "$W/hit6.py" <<'P'
import socket,sys,time
src,dst,first,n=sys.argv[1],sys.argv[2],int(sys.argv[3]),int(sys.argv[4]); keep=[]
for i in range(n):  # to n ports, or with "hosts" to one port of n machines, or with "same" n times
    m=(sys.argv+["ports"])[5]; s=socket.socket(socket.AF_INET6); s.bind((src,0)); s.setblocking(False)
    s.connect_ex((dst+(hex(0x100+i)[2:] if m=="hosts" else ""),first+(i if m=="ports" else 0))); keep.append(s)
time.sleep(0.5); good=0
for s in keep:
    try: s.getpeername(); good+=1
    except OSError: pass
print(good)
P
hit6() { $I python3 "$W/hit6.py" "$@"; }
$L python3 -c "
import socket; s=socket.create_server(('::',82),backlog=500,family=socket.AF_INET6); k=[]
while 1: k.append(s.accept())" &
(cd "$W/www"; exec $L python3 -m http.server 83 --bind ::) >/dev/null 2>&1 &
(exec python3 -c "
import socket; s=socket.create_server(('::',22),backlog=50,family=socket.AF_INET6,dualstack_ipv6=False); k=[]
while 1: k.append(s.accept())") &
api POST discard >/dev/null
put "c['protect']=dict(conn_rate=40,conn_max=15,trusted=['2001:db8:d::/64']); c['rules'].append(dict(id='w6',enabled=True,interface='wan',action='pass',proto='tcp',src='any',src_port='',dst='2001:db8:1::50',dst_port='82,83',log=False,description='web')); c['rules'].append(dict(id='s6',enabled=True,interface='wan',action='pass',proto='tcp',src='any',src_port='',dst='self',dst_port='22',log=False,description='ssh'))" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
from6() { $I $C --interface "$1" "http://[2001:db8:1::50]:83/"; }
has() { bans | tr ' ' '\n' | grep -qx "$1"; }
ok "a rule lets IPv6 visitors in"            from6 2001:db8:a::1
hit6 2001:db8:a::1 2001:db8:1::50 2000 8 >/dev/null; ok "8 closed ports: still welcome" from6 2001:db8:a::1
hit6 2001:db8:b::1 2001:db8:1::50 2000 40 >/dev/null; no "port scanner is blocked"      from6 2001:db8:b::1
no "with every other address of its /64"     from6 2001:db8:b::2
ok "listed as one network"                   has 2001:db8:b::
ok "others still get in"                     from6 2001:db8:a::1
hit6 2001:db8:c::1 2001:db8:1:: 443 40 hosts >/dev/null; no "looking for machines is a scan too" from6 2001:db8:c::2
hit6 2001:db8:d::1 2001:db8:1::50 2000 40 >/dev/null; ok "trusted network is not blocked" from6 2001:db8:d::1
hit6 2001:db8:f::8 2001:db8:1::50 2000 40 >/dev/null; no "a neighbour on WAN is blocked"  from6 2001:db8:f::8
ok "but not the others on its network"       from6 2001:db8:f::9
ip -6 neigh flush dev wan0; ok "the router can still be found" from6 2001:db8:a::1
put "c['hostname']='fw3'" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
no "still blocked after other changes"       from6 2001:db8:b::3
ok "unblock"                                 api DELETE bans/2001:db8:b::
ok "gets in again"                           from6 2001:db8:b::2
ok "block by hand"                           api POST bans -d '{"IP":"2001:db8:b::77","Minutes":5}'
no "takes the whole /64"                     from6 2001:db8:b::1
no "trusted network cannot be blocked"       api POST bans -d '{"IP":"2001:db8:d::9","Minutes":5}'
got=$(hit6 2001:db8:e::1 2001:db8:1::50 82 30 same); ok "open connections are limited ($got of 30)" test "$got" -le 15 -a "$got" -ge 12
got=$(hit6 2001:db8:e::2 2001:db8:1::50 82 30 same); ok "another address does not help ($got of 30)" test "$got" -le 3
ssh6() { $1 python3 -c "import socket; socket.create_connection(('$2',22),1.5,('$3',0))"; }
ok "SSH from outside where a rule allows it" ssh6 "$I" 2001:db8:f::2 2001:db8:a::1
for k in 1 2 3 1 2 3 1 2; do ssh6 "$I" 2001:db8:f::2 2001:db8:a::$k >/dev/null 2>&1; done || true
ok "many SSH logins from changing addresses" has 2001:db8:a::
guess6() { $L curl -gsk -m 5 --interface "$1" -X POST 'https://[2001:db8:1::1]:8443/api/login' -d "{\"User\":\"admin\",\"Password\":\"$2\"}"; }
for i in 1 2 3 4 5; do guess6 2001:db8:1::51 "wrong$i" >/dev/null; done
ok "LAN guesser may not sign in"             sh -c "$(declare -f guess6); L='$L'; guess6 2001:db8:1::51 e2e-password | grep -q 'wrong passwords'"
no "nor use SSH"                             ssh6 "$L" 2001:db8:1::1 2001:db8:1::51
ok "another LAN machine is not affected"     ssh6 "$L" 2001:db8:1::1 2001:db8:1::50
ok "its Internet goes on"                    $L $C --interface 2001:db8:1::51 "http://203.0.113.9/" -o /dev/null -4 --interface 192.168.1.50
for k in 1 2 3 4 5 6; do $L ip addr add 2001:db8:1::7$k/64 dev eth0 nodad; for i in 1 2 3; do guess6 2001:db8:1::7$k "wrong$i" >/dev/null; done; done
ok "guessing with changing addresses ends"   sh -c "$(declare -f guess6); L='$L'; guess6 2001:db8:1::50 e2e-password | grep -q 'wrong passwords'"
ok "IPv4 is left for the others"             sh -c "$(declare -f guess); L='$L'; guess e2e-password | grep -q true"
b=$(n); api POST audit >/dev/null; ok "no false alarm from the lists" test "$(n)" = "$b"

echo "-- a machine inside that probes the firewall"
put "c['protect']={}" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
$L ip addr add 192.168.1.90/24 dev eth0; $L ip addr add 192.168.1.91/24 dev eth0
knock() { $L python3 -c "
import socket,time; k=[]
for p in range(4000,4000+$2):
    s=socket.socket(); s.bind(('$1',0)); s.setblocking(False); s.connect_ex(('192.168.1.1',p)); k.append(s)
time.sleep(0.5)"; }
page() { $L curl -sk -m 4 -o /dev/null --interface "$1" https://192.168.1.1:8443/; }
knock 192.168.1.91 8;                        ok "8 ports: still welcome"          page 192.168.1.91
knock 192.168.1.90 30;                       no "a prober loses the admin page"   page 192.168.1.90
ok "but keeps the Internet"                  $L $C --interface 192.168.1.90 http://203.0.113.9/
asks() { $L python3 -c "
import socket; s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.bind(('$1',0)); s.settimeout(3)
q=b'\\x12\\x34\\x01\\x00\\x00\\x01\\x00\\x00\\x00\\x00\\x00\\x00\\x09localhost\\x00\\x00\\x01\\x00\\x01'
s.sendto(q,('192.168.1.1',53)); s.recv(100)"; }
echo "      (names answer the machine beside it: $(asks 192.168.1.91 >/dev/null 2>&1 && echo yes || echo no), dnsmasq runs: $(pgrep -c dnsmasq || true))"
ok "and names of the firewall"               asks 192.168.1.90
ok "others are not touched"                  page 192.168.1.91
ok "it is listed"                            sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/protection | grep -q 192.168.1.90"
ok "and let in again by hand"                api DELETE bans/192.168.1.90
ok "welcome again"                           page 192.168.1.90

echo "-- only listed addresses may administer"
put "c['web']['allow']=['192.168.1.91','127.0.0.1']" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
ok "the listed address gets the page"        page 192.168.1.91
no "another one of the LAN does not"         page 192.168.1.90
ok "it still reaches the Internet"           $L $C --interface 192.168.1.90 http://203.0.113.9/
put "c['web']['allow']=[]" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
ok "empty list: as before"                   page 192.168.1.90

echo "-- a rule by hardware address"
mac=$($L cat /sys/class/net/eth0/address 2>/dev/null || $L ip -br link show eth0 | awk '{print $3}')
rule() { put "c['rules']=[r for r in c['rules'] if r['id']!='m1']; c['rules'].insert(0, dict(id='m1',enabled=True,interface='lan',action='block',proto='any',src='$1',dst='any',description=''${2:-}))" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null; }
out() { $L $C --interface "$1" http://203.0.113.9/; }
rule "$mac"
no "the machine with that card is blocked"   out 192.168.1.90
no "also when it takes another address"      out 192.168.1.91
rule "02:00:00:00:00:99,02:00:00:00:00:98"
ok "a rule for other cards leaves it alone"  out 192.168.1.90
rule "$mac" ,src_not=True
ok "everyone but that card: it goes on"      out 192.168.1.90

[ $fails = 0 ] || { echo "$fails failed"; cat "$W/serve.log"; exit 1; }
echo "All attack protection checks passed"
