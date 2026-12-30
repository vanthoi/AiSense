#!/usr/bin/env bash
# VPN test with real WireGuard on both sides. The phone is set up by WireGuard's
# own "wg" program from exactly the text AiSense shows.
. "$(dirname "$0")/lib.sh"
command -v wg >/dev/null || { echo "skip  VPN: the wg program is missing (package wireguard-tools)"; exit 0; }

ip netns add phone; ip -n phone link set lo up
ip -n inet link add ph0 type veth peer name eth0 netns phone
ip -n inet addr add 8.8.4.1/24 dev ph0; ip -n inet link set ph0 up
ip -n phone addr add 8.8.4.50/24 dev eth0; ip -n phone link set eth0 up; ip -n phone route add default via 8.8.4.1
$I sysctl -qw net.ipv4.ip_forward=1; ip route add 8.8.4.0/24 via 203.0.113.9
P="ip netns exec phone"
apply() { api POST apply && api POST confirm; }
# connect <id> [<extra AllowedIPs>]: what the phone's app does with the QR code
connect() {
    api POST "vpn/$1/config" > "$W/r.json"
    python3 -c "import json; print(json.load(open('$W/r.json'))['config'])" > "$W/phone.conf"
    local get; get() { sed -n "s/^$1 = //p" "$W/phone.conf"; }
    $P ip link del wg0 2>/dev/null || true
    $P ip link add wg0 type wireguard
    grep -v '^\(Address\|DNS\|MTU\) ' "$W/phone.conf" > "$W/wg.conf"; $P wg setconf wg0 "$W/wg.conf"
    [ -z "${2:-}" ] || $P wg set wg0 peer "$(get PublicKey)" allowed-ips "$2"
    $P ip addr add "$(get Address)" dev wg0; $P ip link set wg0 mtu "$(get MTU)" up
    local r; for r in $($P wg show wg0 allowed-ips | cut -f2); do
        case "$r" in   # a default route would also catch the tunnel itself, which the app avoids
        ::/0) ;;
        0.0.0.0/0) for r in 203.0.113.9 192.168.1.0/24 10.77.0.1; do $P ip route replace "$r" dev wg0; done ;;
        *) $P ip route replace "$r" dev wg0 ;;
        esac
    done
}
vping() { $P ping -c1 -W2 10.77.0.1; }
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null

echo "-- VPN settings"
no "no VPN device by default"                ip link show vpn0
no "network of the LAN is refused"           put "c['vpn']=dict(enabled=True,address='192.168.1.9/24')"
no "text cannot get into the phone's file"   put "c['vpn']=dict(enabled=True,host='a.example.com\nPostUp = x')"
no "port taken by a port forward is refused" put "c['port_forwards'].append(dict(id='f1',enabled=True,interface='wan',proto='udp',src='any',port='51800-51900',target='192.168.1.50',target_port='',description='')); c['vpn']=dict(enabled=True)"
ok "two devices added"                       put "c['vpn']=dict(enabled=True,peers=[dict(id='p1',name='Phone',access='home'),dict(id='p2',name='Laptop',access='all')])"
no "not usable before Apply"                 api POST vpn/p1/config
ok "apply"                                   apply
api GET state > "$W/s.json"
ok "addresses are handed out"                sh -c "grep -q 10.77.0.2 $W/s.json && grep -q 10.77.0.3 $W/s.json"
no "keys are not in the page's data"         grep -q '_key' "$W/s.json"
ok "keys are on disk only encrypted"         python3 -c "
import json; v=json.load(open('$W/config.json'))['vpn']; k=[v['private_key']]+[p[x] for p in v['peers'] for x in ('private_key','shared_key')]
assert len(k)==5 and all(x.startswith('enc:') for x in k)"

echo "-- home network only"
connect p1
no "no DNS server is forced on it"           grep -q ^DNS "$W/phone.conf"
ok "phone connects"                          vping
ok "reaches a machine at home"               $P $C http://192.168.1.50/
ok "home can reach the phone"                $L ping -c1 -W2 10.77.0.2
no "cannot open the admin page"              $P $C https://10.77.0.1:8443/
no "nor by its LAN address"                  $P $C https://192.168.1.1:8443/
: > "$W/inet.log"; $P $C -o /dev/null http://203.0.113.9/ || true
ok "web goes out directly, not through home" grep -q '^8.8.4.50 ' "$W/inet.log"
ok "status shows it connected"               sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/vpn | python3 -c 'import json,sys; v=json.load(sys.stdin); p=v[\"peers\"]; sys.exit(not (v[\"running\"] and p[0][\"online\"] and p[0][\"endpoint\"].startswith(\"8.8.4.50:\") and p[0][\"received\"]>0 and not p[1][\"online\"]))'"
connect p1 0.0.0.0/0,10.77.0.1/32
ok "phone asks for more than it may"         vping
no "cannot use the Internet of home by force" $P $C http://203.0.113.9/

echo "-- changes while connected"
ok "the log notes who connected"             timeout 20 sh -c "until grep -q 'WireGuard: device \"Phone\" connected from 8.8.4.50' $W/serve.log; do sleep 1; done"
hand() { wg show vpn0 latest-handshakes | sort -k2 -n | tail -1; }
before=$(hand); sleep 1
put "c['vpn']['peers'].append(dict(id='p3',name='Tablet',access='home',admin=True))" >/dev/null; apply >/dev/null
ok "adding a device disturbs nobody"         test "$(hand)" = "$before"
ok "still connected"                         vping
ok "the old QR code stays valid"             sh -c "$P true; curl -sk -b $W/jar -X POST https://127.0.0.1:8443/api/vpn/p1/config | cmp - $W/r.json"
put "c['vpn']['peers'][0]['disabled']=True" >/dev/null; api POST apply >/dev/null
no "device turned off is locked out"         vping
api POST rollback >/dev/null; api POST discard >/dev/null
# The phone notices after up to 15 seconds that its session is gone.
ok "back after undo"                         timeout 20 sh -c "until $P ping -c1 -W1 10.77.0.1; do :; done"
b=$(api GET state | python3 -c "import json,sys; print(len(json.load(sys.stdin)['audit']['incidents']))"); api POST audit >/dev/null
ok "no false alarm"                          test "$b" = 0

echo "-- everything through the VPN"
connect p2
ok "its DNS is AiSense"                      grep -q '^DNS = 10.77.0.1$' "$W/phone.conf"
ok "phone connects"                          vping
: > "$W/inet.log"
ok "reaches the Internet"                    $P $C http://203.0.113.9/
ok "through the WAN of home"                 grep -q '^203.0.113.2 ' "$W/inet.log"
ok "large packets pass"                      $P ping -c1 -W2 -M do -s 1392 10.77.0.1
ok "DNS server answers"                      $P python3 -c "
import socket; s=socket.create_connection(('10.77.0.1',53),2)"
ok "reaches a machine at home"               $P $C http://192.168.1.50/

echo "-- admin device"
connect p3
ok "opens the admin page"                    $P $C https://10.77.0.1:8443/

echo "-- strangers"
$P ip link del wg0
no "Internet cannot reach the admin page"    $P $C https://203.0.113.2:8443/
ok "port stays silent"                       $P python3 -c "
import socket; s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.settimeout(1); s.connect(('203.0.113.2',51820)); s.send(b'x'*148)
try: s.recv(99); raise SystemExit(1)
except socket.timeout: pass"
ip link del vpn0; sleep 16
ok "a deleted device comes back by itself"   wg show vpn0
connect p1; ok "and phones connect again"    vping
put "c['vpn']['enabled']=False" >/dev/null; apply >/dev/null
no "turning it off removes the device"       ip link show vpn0
no "and closes the port"                     sh -c "nft list ruleset | grep -q 51820"

[ $fails = 0 ] || { echo "$fails failed"; cat "$W/serve.log"; exit 1; }
echo "All VPN checks passed"
