#!/usr/bin/env bash
# End-to-end test: LAN client <-> AiSense <-> "Internet", with real nftables
# and dnsmasq, inside unprivileged namespaces. Touches nothing on the host.
#   NFT_ROOT=/path  use nft/dnsmasq unpacked from .deb files instead of installed ones
. "$(dirname "$0")/lib.sh"

echo "-- traffic"
ok "LAN reaches Internet"                    $L $C http://203.0.113.9/
ok "LAN traffic is masqueraded"              grep -q '^203.0.113.2 ' "$W/inet.log"
no "Internet cannot reach LAN host"          $I $C http://192.168.1.50/
no "Internet cannot reach admin UI"          $I $C https://203.0.113.2:8443/
no "Internet cannot ping firewall"           $I ping -c1 -W1 203.0.113.2
ok "LAN reaches admin UI"                    $L $C https://192.168.1.1:8443/
# What update.sh asks of a new version: the page, and the service behind it.
ok "health: the page and the service answer"  dist/aisense health -config "$W/config.json"
echo '{"web":{"port":1}}' > "$W/noweb.json"
no "health: a page that is not there"         dist/aisense health -config "$W/noweb.json"

echo "-- API"
no "API needs login"                         api GET state
no "wrong password rejected"                 api POST login -d '{"User":"admin","Password":"nope"}'
ok "login"                                   api POST login -d '{"User":"admin","Password":"e2e-password"}'
no "cross-site request rejected"             api POST discard -H 'Sec-Fetch-Site: cross-site'
api GET state > "$W/s.json" || true
ok "state is readable after login"           grep -q '"interfaces"' "$W/s.json"
no "password hash is not exposed"            grep -q pbkdf2 "$W/s.json"
no "invalid rule rejected"                   put "c['rules'].append($R,id='x1',interface='lan',action='pass',dst='1.1.1.1; accept',dst_port=''))"
ok "save draft: block 8081, alias, forward"  put "c['aliases'].append(dict(name='alt',type='port',values=['8081','9000-9010'],description='')); c['rules'].insert(0,$R,id='b1',interface='lan',action='reject',dst='any',dst_port='@alt')); c['port_forwards'].append(dict(id='f1',enabled=True,interface='wan',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='80',description='web'))"
ok "draft has no effect yet"                 $L $C http://203.0.113.9:8081/
ok "apply"                                   api POST apply
no "alias rule blocks 8081"                  $L $C http://203.0.113.9:8081/
ok "port 80 still allowed"                   $L $C http://203.0.113.9/
ok "port forward works"                      $I $C http://203.0.113.2:8080/
no "forward opens only its own port"         $I $C http://192.168.1.50/
ok "rollback"                                api POST rollback
no "forward gone after rollback"             $I $C http://203.0.113.2:8080/
ok "apply again"                             api POST apply
ok "confirm"                                 api POST confirm
ok "persisted for boot"                      grep -q 'dnat ip to 192.168.1.50:80' "$W/state/ruleset.nft"
ok "boot ruleset loads"                      nft -f "$W/state/ruleset.nft"

echo "-- integrity"
heals() { local b; b=$(n); api POST audit >/dev/null; [ "$(n)" = $((b+1)) ] && last | grep -q 'True$'; }
api POST audit >/dev/null; ok "no false alarm" test "$(n)" = 0
nft insert rule $T input accept;             ok "injected rule detected"      heals
no "injected rule removed"                   $I $C https://203.0.113.2:8443/
nft flush chain $T if_lan;                   ok "deleted rules detected"      heals
ok "deleted rules restored"                  $L $C http://203.0.113.9/
nft delete table $T;                         ok "deleted table detected"      heals
no "table restored and filtering"            $I $C http://192.168.1.50/
nft add element $T p_alt '{ 22 }';           ok "changed alias detected"      heals
echo > "$W/state/ruleset.nft";               ok "changed boot file detected"  heals
ok "boot file restored"                      nft -c -f "$W/state/ruleset.nft"
put "c['rules']=[r for r in c['rules'] if r['id']!='b1']" >/dev/null; api POST apply >/dev/null; api POST confirm >/dev/null
no "deleted rule is gone from the kernel"    sh -c "nft list table $T | grep -q r:b1"
before=$(n); api POST audit >/dev/null;      ok "counters and edits raise no alarm" test "$(n)" = "$before"
nft add table ip other; api POST audit >/dev/null; api GET state > "$W/s.json"; ok "foreign table reported" grep -q 'ip other' "$W/s.json"

echo "-- MSS and MAC"
cat > "$W/mss.py" <<'P'
import socket
s = socket.create_server(("", 82))
while True:
    c, _ = s.accept()
    c.sendall(b"%d\n" % c.getsockopt(socket.IPPROTO_TCP, socket.TCP_MAXSEG)); c.close()
P
$I python3 "$W/mss.py" & sleep 0.3
mss() { $L python3 -c 'import socket; print(socket.create_connection(("203.0.113.9", 82), 3).recv(9).decode())'; }
mac() { ip -br link show lan0 | grep -q "$1"; }
ok "full size segments without a limit"      test "$(mss)" -gt 1400
no "multicast MAC rejected"                  put "c['interfaces'][1]['clone_mac']='01:00:5e:00:00:01'"
no "MSS above the card's limit rejected"     put "c['interfaces'][0]['mss']=1500"
put "c['interfaces'][0]['mss']=1000; c['interfaces'][1]['clone_mac']='A4:12:42:00:00:09'" >/dev/null; api POST apply >/dev/null
ok "MSS limit reaches the server"            test "$(mss)" -le 1000
ok "card shows the other MAC"                mac a4:12:42:00:00:09
ok "LAN still works with the other MAC"      $L $C http://203.0.113.9/
api POST audit >/dev/null; ok "no alarm from the change" test "$(n)" = "$before"
ok "undo"                                    api POST rollback
ok "own MAC is back"                         mac 02:00:00:00:00:02
ok "LAN works after undo"                    $L $C http://203.0.113.9/
ok "no MSS limit after undo"                 test "$(mss)" -gt 1400

echo "-- interface options"
$I ip addr add 198.51.100.9/32 dev lo; $I ip addr add 9.9.9.9/32 dev lo; for a in 198.51.100.9 9.9.9.9; do ip route add $a via 203.0.113.9; done
bogon() { $I $C --interface 198.51.100.9 http://203.0.113.2:8080/; }
ok "reserved source passes when allowed"     bogon
no "turning off the only way in is refused"  put "c['interfaces'][1]['disabled']=True"
no "MTU out of range rejected"               put "c['interfaces'][1]['mtu']=100"
put "c['interfaces'][0]['block_bogons']=True" >/dev/null; api POST apply >/dev/null
no "bogon source blocked"                    bogon
ok "other sources still pass"                $I $C --interface 9.9.9.9 http://203.0.113.2:8080/
api POST rollback >/dev/null; put "c['interfaces'][0]['disabled']=True" >/dev/null; api POST apply >/dev/null
no "nothing gets out of a disabled WAN"      $L $C http://203.0.113.9/
no "nothing gets in through it"              $I $C http://203.0.113.2:8080/
ok "LAN still reaches the admin page"        $L $C https://192.168.1.1:8443/
api POST rollback >/dev/null; ok "WAN works after undo" $L $C http://203.0.113.9/

echo "-- encrypted DNS"
no "server without a certificate name is refused" put "c['dns']={'upstreams':['203.0.113.9'],'encrypt':True}"
put "c['dns']={'upstreams':['9.9.9.9','203.0.113.9#dns.example.com'],'encrypt':True}" >/dev/null; api POST apply >/dev/null
ok "names go to systemd-resolved only"       sh -c "[ \"\$(grep ^server= $W/dnsmasq.conf)\" = server=127.0.0.54 ]"
ok "which encrypts and checks names"         sh -c "grep -q '^DNS=9.9.9.9#dns.quad9.net 203.0.113.9#dns.example.com$' $W/resolved.conf && grep -q ^DNSOverTLS=yes $W/resolved.conf"
ok "and can read its settings"               sh -c "[ \$(stat -c %a $W/resolved.conf) = 644 ]"
api POST rollback >/dev/null
no "undo removes them"                       test -e $W/resolved.conf
ok "undo restores the DNS servers"           grep -q '^server=203.0.113.9$' $W/dnsmasq.conf

echo "-- fallback rules"
sed -n '/^const lockdown = `/,/^`/p' internal/engine/protect.go | sed 's/^const lockdown = `//; s/^`$//; s/%[ds]/22, 8443/' > "$W/lockdown.nft"
pkill -STOP -f "^nft monitor" # or AiSense puts its rules back before we have looked
sleep 6 # a check it had already set for its own last change runs out
ok "they load"                               nft -f "$W/lockdown.nft"
no "nothing passes through"                  $L $C http://203.0.113.9/
ok "LAN still reaches the admin page"        $L $C https://192.168.1.1:8443/
no "Internet does not"                       $I $C https://203.0.113.2:8443/
api POST audit >/dev/null; ok "AiSense puts its own rules back" $L $C http://203.0.113.9/
pkill -CONT -f "^nft monitor"; sleep 6
nft insert rule inet aisense forward drop
sleep 3; ok "a change from outside is undone at once" $L $C http://203.0.113.9/
ok "and names the program that made it"      grep -q 'changed by program nft' "$W/state/incidents.json"

echo "-- DHCP"
leased() { for _ in 1 2 3 4 5; do $L python3 test/dhcp_probe.py eth0 192.168.1.100 192.168.1.200 && return 0; sleep 1; done; return 1; } # dnsmasq may be slow on a busy machine
ok "client gets a lease from dnsmasq"        leased
no "no DHCP on WAN"                          $I python3 test/dhcp_probe.py eth0 192.168.1.100 192.168.1.200

[ $fails = 0 ] || { echo "$fails failed"; cat "$W/serve.log"; exit 1; }
echo "All checks passed"
