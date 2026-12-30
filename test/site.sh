#!/usr/bin/env bash
# Site-to-site: AiSense joined with an office whose router is set up by
# WireGuard's own "wg" program from exactly the text AiSense shows.
. "$(dirname "$0")/lib.sh"
command -v wg >/dev/null || { echo "skip  site-to-site: the wg program is missing (package wireguard-tools)"; exit 0; }
cp /etc/hosts "$W/hosts"; echo "8.8.4.50 office.example.com" >> "$W/hosts"; mount --bind "$W/hosts" /etc/hosts
for n in office desk; do ip netns add $n; ip -n $n link set lo up; done
ip -n inet link add of0 type veth peer name eth0 netns office
ip -n inet addr add 8.8.4.1/24 dev of0; ip -n inet link set of0 up; $I sysctl -qw net.ipv4.ip_forward=1; ip route add 8.8.4.0/24 via 203.0.113.9
O="ip netns exec office"; D="ip netns exec desk"
$O ip addr add 8.8.4.50/24 dev eth0; $O ip link set eth0 up; $O ip route add default via 8.8.4.1; $O sysctl -qw net.ipv4.ip_forward=1
$O ip link add lan type veth peer name eth0 netns desk; $O ip addr add 192.168.20.1/24 dev lan; $O ip link set lan up
$D ip addr add 192.168.20.50/24 dev eth0; $D ip link set eth0 up; $D ip route add default via 192.168.20.1
(cd "$W/www"; exec $D python3 -m http.server 80) >/dev/null 2>&1 &
apply() { api POST apply && api POST confirm; }
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
wg genkey > "$W/office.key"; PUB=$(wg pubkey < "$W/office.key")
SITE="id='s1',name='Office',public_key='$PUB',host='office.example.com',networks=['192.168.20.0/24'],reach=['lan']"

echo "-- settings"
no "same network on both sides is refused"  put "c['vpn']=dict(enabled=True,sites=[dict($SITE)|dict(networks=['192.168.1.0/24'])])"
no "everything (0.0.0.0/0) is refused"      put "c['vpn']=dict(enabled=True,sites=[dict($SITE)|dict(networks=['0.0.0.0/0'])])"
no "damaged key is refused"                 put "c['vpn']=dict(enabled=True,sites=[dict($SITE)|dict(public_key='abc')])"
no "unknown LAN is refused"                 put "c['vpn']=dict(enabled=True,sites=[dict($SITE)|dict(reach=['opt9'])])"
ok "site added"                             put "c['vpn']=dict(enabled=True,sites=[dict($SITE,shared=True)])"
ok "apply"                                  apply
no "the shared key is not in the page's data" sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/state | grep -q shared_key"
ok "and on disk only encrypted"             python3 -c "
import json; s=json.load(open('$W/config.json'))['vpn']['sites'][0]; assert s['shared_key'].startswith('enc:')"
ok "route to the office"                    sh -c "ip route get 192.168.20.50 | grep -q 'dev vpn0 src 192.168.1.1'"

echo "-- connected"
api POST vpn/sites/s1/config | python3 -c "import json,sys; print(json.load(sys.stdin))" > "$W/peer.conf"
ok "text tells what the office needs"       sh -c "grep -q '^AllowedIPs = 192.168.1.0/24$' $W/peer.conf && grep -q '^Endpoint = 203.0.113.2:51820$' $W/peer.conf && grep -q ^PresharedKey $W/peer.conf"
{ echo "[Interface]"; echo "PrivateKey = $(cat "$W/office.key")"; echo "ListenPort = 51820"; grep -v Endpoint "$W/peer.conf"; } > "$W/wg.conf" # it only waits: AiSense has to connect
$O ip link add wg0 type wireguard; $O wg setconf wg0 "$W/wg.conf"; $O ip link set wg0 mtu 1420 up; $O ip route add 192.168.1.0/24 dev wg0
ok "LAN reaches a machine in the office"    timeout 20 sh -c "until $L $C http://192.168.20.50/; do sleep .5; done"
ok "the office reaches a machine here"      $D $C http://192.168.1.50/
ok "AiSense itself reaches the office"      ping -c1 -W2 192.168.20.50
ok "large packets pass"                     $L ping -c1 -W2 -M do -s 1392 192.168.20.50
no "the office cannot open the admin page"  $D $C https://192.168.1.1:8443/
no "nor use the Internet through here"      sh -c "$O ip route add 203.0.113.0/24 dev wg0; $O wg set wg0 peer $(sed -n 's/^PublicKey = //p' "$W/peer.conf") allowed-ips 192.168.1.0/24,203.0.113.0/24; $D $C http://203.0.113.9/; r=\$?; $O ip route del 203.0.113.0/24 dev wg0; exit \$r"
ok "status shows it connected"              sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/vpn | python3 -c 'import json,sys; s=json.load(sys.stdin)[\"sites\"][0]; sys.exit(not (s[\"online\"] and s[\"received\"]>0))'"
hand() { wg show vpn0 latest-handshakes | cut -f2 | sort -n | tail -1; }; before=$(hand)
put "c['vpn']['peers']=[dict(id='p1',name='Phone',access='home')]" >/dev/null; apply >/dev/null
ok "adding a phone does not disturb it"     sh -c "[ \"$(hand)\" = $before ] && $L $C http://192.168.20.50/"

echo "-- never in the clear"
$I nft -f - <<'N'
table ip seen {
 chain c {
  type filter hook prerouting priority -300;
  ip daddr 192.168.20.0/24 counter
 }
}
N
count() { $I nft list table ip seen | sed -n 's/.*counter packets \([0-9]*\).*/\1/p'; }
ip link del vpn0; for _ in 1 2 3; do $L ping -c1 -W1 192.168.20.50 >/dev/null 2>&1 || true; done
ok "nothing left by WAN while it was gone"  test "$(count)" = 0
ok "the tunnel comes back by itself"        timeout 25 sh -c "until $L $C http://192.168.20.50/; do sleep .5; done"

echo "-- who may open what"
put "c['vpn']['sites'][0].update(reach=[],admin=True)" >/dev/null; apply >/dev/null
ok "this side still reaches the office"     $L $C http://192.168.20.50/
no "but not the other way round"            $D $C http://192.168.1.50/
ok "admin page allowed"                     $D $C https://192.168.1.1:8443/
put "c['rules'].insert(0,dict(id='b1',enabled=True,interface='lan',action='block',proto='any',src='any',dst='192.168.20.0/24',description=''))" >/dev/null; apply >/dev/null
no "a rule of LAN blocks the way there"     $L ping -c1 -W1 192.168.20.50
put "c['rules'].pop(0); c['vpn']['sites'][0]['reach']=['lan']" >/dev/null; apply >/dev/null

echo "-- the office gets a new address"
sed 's/^8.8.4.50 office/8.8.4.60 office/' /etc/hosts > "$W/h2"; cat "$W/h2" > /etc/hosts; $O ip link set wg0 down; $O ip addr add 8.8.4.60/24 dev eth0; $O ip addr del 8.8.4.50/24 dev eth0; $O ip addr show dev eth0 | grep -q 8.8.4.60 || $O ip addr add 8.8.4.60/24 dev eth0
$O ip route replace default via 8.8.4.1; $O ip link del wg0; $O ip link add wg0 type wireguard; $O wg setconf wg0 "$W/wg.conf"; $O ip link set wg0 mtu 1420 up; $O ip route add 192.168.1.0/24 dev wg0
put "c['vpn']['sites'][0]['port']=51821" >/dev/null; $O wg set wg0 listen-port 51821; apply >/dev/null # a changed port is looked up at once; otherwise after 3 minutes of silence
ok "found again by its name"                timeout 20 sh -c "until $L $C http://192.168.20.50/; do sleep .5; done"
ok "at the new address"                     sh -c "wg show vpn0 endpoints | grep -q '8.8.4.60:51821'"

echo "-- end"
b=$(api GET state | python3 -c "import json,sys; print(len(json.load(sys.stdin)['audit']['incidents']))")
ok "no false alarm"                         test "$b" = 0
put "c['vpn']['sites']=[]" >/dev/null; apply >/dev/null
no "deleting it removes the route"          sh -c "ip route | grep -q 192.168.20"
no "and the rules"                          sh -c "nft list ruleset | grep -q 192.168.20"

[ $fails = 0 ] || { echo "$fails failed"; tail -40 "$W/serve.log"; exit 1; }
echo "All site-to-site checks passed"
