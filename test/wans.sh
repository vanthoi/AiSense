#!/usr/bin/env bash
# Two providers that both lead to the same "Internet": 1.1.1.1 and 8.8.8.8
# exist behind each, and say which one a connection came through.
# SAME=1: both providers use the same network, gateway and even address, as two
# home routers do; only the parts that differ then.
WAN2=1
. "$(dirname "$0")/lib.sh"
sysctl -qw net.ipv6.conf.all.forwarding=1
ip netns exec lan sysctl -qw net.ipv6.conf.all.accept_dad=0 net.ipv6.conf.eth0.accept_dad=0
for x in "inet 1 2001:db8:f1" "inet2 2 2001:db8:f2"; do set -- $x
    N="ip netns exec $1"
    for a in 1.1.1.1 8.8.8.8 9.9.9.9; do $N ip addr add $a/32 dev lo; done
    for a in 2606:4700:4700::1111 2001:4860:4860::8888; do $N ip addr add $a/128 dev lo nodad; done
    ip addr add $3::2/64 dev wan${2/1/0} nodad; $N ip addr add $3::9/64 dev eth0 nodad
    mkdir "$W/isp$2"; echo "isp$2" > "$W/isp$2/index.html"
    (cd "$W/isp$2"; exec $N python3 -m http.server 8000 --bind ::) > "$W/isp$2.log" 2>&1 &
    $N python3 -c "
import socket
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.bind(('1.1.1.1', 5000))
while True: s.sendto(b'isp$2', s.recvfrom(99)[1])" &
done
$I ip route add 2001:db8:1::/64 via 2001:db8:f1::2
ip -6 route add default via 2001:db8:f1::9 metric 512; ip -6 route add default via 2001:db8:f2::9 metric 3000
ip addr add 2001:db8:1::1/64 dev lan0 nodad; $L ip addr add 2001:db8:1::50/64 dev eth0 nodad; $L ip route add default via 2001:db8:1::1
apply() { api POST apply && api POST confirm; }
via() { [ "$($L curl -s -m 2 "http://${1}:8000/")" = "$2" ]; }
until_() { local n; for n in $(seq "$1"); do "${@:2}" && return; sleep 0.25; done; return 1; } # quarters of a second
state() { api GET gateways | python3 -c "import json,sys; v=json.load(sys.stdin); w={x['id']:x for x in v['wans']}; sys.exit(not ($1))"; }
off() { for a in 1.1.1.1 8.8.8.8; do ip -n $1 addr del $a/32 dev lo; done; }
on() { for a in 1.1.1.1 8.8.8.8; do ip -n $1 addr add $a/32 dev lo; done; }
# The end of a cable loses its IPv6 addresses when it goes down.
plug() { ip -n inet link set eth0 up; $I ip addr replace 2001:db8:f1::9/64 dev eth0 nodad; $I ip route replace 2001:db8:1::/64 via 2001:db8:f1::2; }
W1="c['interfaces'][0]" W2="c['interfaces'][2]" L6="c['interfaces'][1]"
rule() { echo "dict(id='$1',enabled=True,interface='lan',action='pass',proto='any',src='any',src_port='',dst='$2',dst_port='',log=False,description='',gateway='$3',gateway_strict=$4)"; }
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null

echo "-- two WANs"
ok "saved"                                   put "$W1['health']=dict(down=2); $W2['health']=dict(down=2); $W1['ipv6']={}; c['port_forwards'].append(dict(id='f1',enabled=True,interface='wan2',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='80',description='')); c['web']['wan_admin']=True"
ok "apply"                                   apply
ok "both are watched and work"               until_ 20 state "w['wan']['v4']['state']==w['wan2']['v4']['state']=='up' and w['wan2']['v4']['pinged'] and w['wan2']['v4']['delay']>0 and w['wan']['active'] and not w['wan2']['active']"
ok "the first one is used"                   via 1.1.1.1 isp1
ok "a port opened on the second one works"   $I2 $C --interface 9.9.9.9 http://$A2:8080/
ok "and the admin page through it"           $I2 $C --interface 9.9.9.9 https://$A2:8443/

echo "-- rules choose the way"
no "a gateway that does not exist"           put "c['rules'].insert(0,$(rule g1 8.8.8.8 wan3 False))"
put "c['rules'].insert(0,$(rule g1 8.8.8.8 wan2 False)); c['rules'].insert(1,$(rule g2 9.9.9.9 wan True))" >/dev/null; apply >/dev/null
ok "its destination goes out by the second"  until_ 8 via 8.8.8.8 isp2
ok "the rest does not"                       via 1.1.1.1 isp1
ok "nor does the LAN itself"                 $L $C https://192.168.1.1:8443/

echo "-- the first provider has no Internet, but the cable is in"
$L python3 -u -c "
import socket, time
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.connect(('1.1.1.1', 5000)); s.settimeout(.2)
while True: # one connection that never pauses, like a game
    try: s.send(b'x'); print(s.recv(99).decode(), flush=True)
    except OSError: pass
    time.sleep(.1)" > "$W/udp" 2>/dev/null &
sleep 0.5; ok "a long UDP connection uses the first" test "$(tail -1 "$W/udp")" = isp1
off inet
ok "new connections move"                    until_ 24 via 1.1.1.1 isp2
ok "the UDP connection moves as well"        until_ 8 sh -c "[ \$(tail -1 $W/udp) = isp2 ]"
no "a rule for one WAN only does not"        via 9.9.9.9 isp2
no "and gets nothing at all"                 via 9.9.9.9 isp1
ok "the page says why"                       state "w['wan']['v4']['why'].startswith('No answer') and w['wan2']['active'] and any(e['name']=='WAN' and not e['up'] for e in v['events'])"
on inet
ok "back when it works again"                until_ 40 via 1.1.1.1 isp1
ok "strict rule works again"                 via 9.9.9.9 isp1
sleep 0.5; ok "what runs stays where it is"  test "$(tail -1 "$W/udp")" = isp2

echo "-- the cable is pulled"
ip -n inet link set eth0 down; ok "moves at once" until_ 8 via 1.1.1.1 isp2
plug; ok "moves back"    until_ 48 via 1.1.1.1 isp1
ok "second fails: its rule uses the first"   sh -c "ip -n inet2 link set eth0 down; sleep 1.5; [ \$($L curl -s -m 2 http://8.8.8.8:8000/) = isp1 ]"
ip -n inet2 link set eth0 up; $I2 ip addr replace 2001:db8:f2::9/64 dev eth0 nodad

[ -z "${SAME:-}" ] || { [ $fails = 0 ] || { echo "$fails failed"; exit 1; }; echo "All checks passed"; exit 0; }
echo "-- groups"
until_ 48 state "w['wan2']['v4']['state']=='up'" || true
put "c['routing']=dict(groups=[dict(id='gw1',name='Both',members=[dict(wan='wan',tier=1),dict(wan='wan2',tier=1)]),dict(id='gw2',name='Second first',members=[dict(wan='wan',tier=2),dict(wan='wan2',tier=1)])],default='gw2'); c['rules'][0]['gateway']='gw1'" >/dev/null; apply >/dev/null
ok "default follows the group"               until_ 8 via 1.1.1.1 isp2
many() { for _ in $(seq 16); do $L curl -s -m 2 http://8.8.8.8:8000/ || true; done | sort | uniq -c | wc -l; }
ok "load is shared"                          test "$(many)" = 2
put "c['routing']['sticky']=True" >/dev/null; apply >/dev/null; sleep 1.2
ok "or each machine keeps to one"            test "$(many)" = 1

echo "-- static route"
ip netns add far; ip -n lan link add far0 type veth peer name eth0 netns far; ip -n far addr add 10.9.0.2/24 dev eth0; ip -n far link set eth0 up; ip -n lan addr add 10.9.0.1/24 dev far0; ip -n lan link set far0 up; ip -n far route add default via 10.9.0.1; $L sysctl -qw net.ipv4.ip_forward=1
put "c['routing']['static']=[dict(id='s1',network='10.9.0.0/24',via='192.168.1.50'),dict(id='s2',network='10.8.0.0/24',via='10.200.0.1')]" >/dev/null; apply >/dev/null
ok "a network behind another router"         until_ 8 ping -c1 -W1 10.9.0.2
ok "one that cannot be reached is reported"  state "'s2' in v['problems'] and 's1' not in v['problems']"

echo "-- IPv6"
ok "saved"                                   put "$L6['ipv6']=dict(mode='static',address='2001:db8:1::1/64'); $W1.update(mode='static',address='203.0.113.2/24',gateway='203.0.113.9',ipv6=dict(mode='static',address='2001:db8:f1::2/64',gateway='2001:db8:f1::9')); $W2.update(mode='static',address='198.51.100.2/24',gateway='198.51.100.9',ipv6=dict(mode='static',address='2001:db8:f2::2/64',gateway='2001:db8:f2::9')); c['routing']['default']=''"
ok "apply"                                   apply
G='[2606:4700:4700::1111]'
ok "goes out by the first"                   until_ 8 via "$G" isp1; sleep 0.2
ok "with its own address"                    grep -q '^2001:db8:1::50 ' "$W/isp1.log"
ip -n inet link set eth0 down
ok "by the second when that fails"           until_ 8 via "$G" isp2
ok "hidden behind its address"               grep -q '^2001:db8:f2::2 ' "$W/isp2.log"
plug
ok "metric keeps the routes apart"           grep -q 'metric: 3000' "$W/netplan.yaml"

echo "-- VPN through the second WAN"
if command -v wg >/dev/null; then
    ip addr add 10.99.0.1/32 dev lo # so that it cannot be mistaken for a WAN address
    put "c['vpn']=dict(enabled=True,host='198.51.100.2',peers=[dict(id='p1',name='Phone',access='home')])" >/dev/null; apply >/dev/null
    api POST vpn/p1/config | python3 -c "import json,sys; print(json.load(sys.stdin)['config'])" > "$W/phone.conf"
    $I2 ip link add wg0 type wireguard; grep -v '^\(Address\|DNS\|MTU\) ' "$W/phone.conf" > "$W/wg.conf"; $I2 wg setconf wg0 "$W/wg.conf"
    $I2 ip addr add "$(sed -n 's/^Address = //p' "$W/phone.conf")" dev wg0; $I2 ip link set wg0 up; $I2 ip route add 10.77.0.1 dev wg0; $I2 ip route replace 192.168.1.0/24 dev wg0
    ok "phone connects"                      $I2 ping -c1 -W2 10.77.0.1
    ok "and reaches a machine at home"       $I2 $C http://192.168.1.50/
fi

echo "-- integrity"
b=$(n); api POST audit >/dev/null;           ok "no false alarm" test "$(n)" = "$b"
ip rule flush; ip rule add pref 32766 lookup main; ip route flush table 100
ok "rules removed by others come back"       until_ 12 sh -c "ip rule | grep -q '^1301:' && ip route show table 100 | grep -q default"
put "c['interfaces']=c['interfaces'][:2]; c['routing']={}; c['port_forwards']=[]; c['rules']=[r for r in c['rules'] if r['id']=='r0']" >/dev/null; apply >/dev/null
ok "one WAN again: nothing is left"          until_ 12 sh -c "! ip rule | grep -q '^1[0-3][0-9][0-9]:' && ! ip -6 rule | grep -q '^1[0-3][0-9][0-9]:' && [ -z \"\$(ip route show table 100; ip route show table 101; ip route show 10.9.0.0/24)\" ] && ! nft list ruleset | grep -q way_in"
ok "and it still works"                      via 1.1.1.1 isp1

[ $fails = 0 ] || { echo "$fails failed"; cat "$W/serve.log"; exit 1; }
echo "All checks passed"
