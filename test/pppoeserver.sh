#!/usr/bin/env bash
# Firewall and pages of the PPPoE server. The kernel's PPP needs real root, so a
# card named like a connection plays the dialled-in device; the protocol itself
# has its own tests.
source "$(dirname "$0")/lib.sh"
cat > "$W/bin/systemctl2" <<S
#!/bin/sh
case "\$*" in *aisense-pppoed*) echo "\$1" >> $W/pppoed.calls; exit 0;; esac
exec $W/bin/systemctl.real "\$@"
S
mv "$W/bin/systemctl" "$W/bin/systemctl.real"; mv "$W/bin/systemctl2" "$W/bin/systemctl"; chmod +x "$W/bin/systemctl"
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }

# the device that dialled in
ip netns add ppp; ip -n ppp link set lo up
ip link add pppoes0 type veth peer name eth0 netns ppp
ip addr add 10.64.0.1 peer 10.64.0.2 dev pppoes0; ip link set pppoes0 up
ip -n ppp addr add 10.64.0.2 peer 10.64.0.1 dev eth0; ip -n ppp link set eth0 up; ip -n ppp route add default via 10.64.0.1
ip -n inet route add 10.64.0.0/24 via 203.0.113.2
P="ip netns exec ppp"
out()  { $P $C http://203.0.113.9/ | grep -q hello; }
home() { $P $C http://192.168.1.50/ | grep -q hello; }
page() { $P curl -sk -m2 -o /dev/null https://10.64.0.1:8443/; }

echo "-- PPPoE Server"
no "nothing passes while it is off"              out
ok "a user who may dial in is added"             api POST users -d '{"name":"ann","password":"ann-secret-pass","enabled":true,"access":["pppoe"],"pppoe_ip":"10.64.0.9"}'
ok "the password is not shown to the page"       sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/users | grep -q '\"pppoe_stored\":true'"
ok "nor kept readable on disk"                   sh -c "! grep -q ann-secret-pass $W/state/users.json"
put "c['pppoe_server']=dict(enabled=True,interface='lan',address='10.64.0.1/24',auth=['mschap2','chap','pap'])" >/dev/null; apply; sleep 1
ok "the service is started"                      grep -q restart "$W/pppoed.calls"
ok "it has the settings"                         grep -q '"device": "lan0"' "$W/pppoe-server/server.json"
ok "and the accounts, the password sealed"       sh -c "grep -q '\"name\":\"ann\"' $W/pppoe-server/accounts.json && ! grep -q ann-secret-pass $W/pppoe-server/accounts.json"
ok "clients reach the Internet"                  out
no "not the local network"                       home
no "nor the admin page"                          page
# A reverse name of a private address is answered without asking anyone.
ask='import socket; s=socket.socket(2,2); s.settimeout(2); s.sendto(b"\x00\x01\x01\x00\x00\x01"+bytes(6)+b"".join(bytes([len(x)])+x for x in b"5.1.168.192.in-addr.arpa".split(b"."))+b"\x00\x00\x0c\x00\x01",("10.64.0.1",53)); s.recv(512)'
ok "but the DNS of the firewall"                 $P python3 -c "$ask"
put "c['rules'].append(dict(id='p1',enabled=True,interface='pppoesrv',action='pass',proto='tcp',src='any',src_port='',dst='192.168.1.50',dst_port='80',log=False,description='t'))" >/dev/null; apply; sleep 0.5
ok "a rule of theirs opens a machine at home"    home
put "c['rules'].insert(0,dict(id='p2',enabled=True,interface='pppoesrv',action='block',proto='tcp',src='any',src_port='',dst='203.0.113.9',dst_port='80',log=False,description='t'))" >/dev/null; apply; sleep 0.5
no "and one blocks a site"                       out
put "c['rules']=[r for r in c['rules'] if r['id'] not in ('p1','p2')]; c['pppoe_server']['closed']=True" >/dev/null; apply; sleep 0.5
no "closed: no Internet without a rule"          out
ok "a user removed leaves the accounts at once"  sh -c "curl -sk -b $W/jar -X DELETE https://127.0.0.1:8443/api/users/ann >/dev/null && ! grep -q '\"name\":\"ann\"' $W/pppoe-server/accounts.json"
ok "who is connected can be asked"               sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/pppoe | grep -qx '\[\]'"
no "LDAP cannot check CHAP"                      put "c['auth_servers']=[dict(id='a1',name='AD',kind='ldap',address='10.0.0.1',base_dn='dc=x',security='starttls')]; c['pppoe_server']['accounts']='a1'"
no "the server is not for a WAN"                 put "c['pppoe_server']['interface']='wan'"
ok "but a RADIUS server can be used"             put "c['auth_servers']=[dict(id='a2',name='NPS',kind='radius',address='10.0.0.2',secret='radius-shared-secret')]; c['pppoe_server']['accounts']='a2'"
apply; sleep 0.5
ok "whose secret is sealed for the server"       sh -c "grep -q '\"Address\": \"10.0.0.2\"' $W/pppoe-server/server.json && ! grep -q radius-shared-secret $W/pppoe-server/server.json"
put "c['pppoe_server']['enabled']=False; c['pppoe_server']['accounts']=''" >/dev/null; apply; sleep 0.5
ok "off: the service is stopped"                 grep -q stop "$W/pppoed.calls"
no "and nothing passes"                          out
ok "its files are gone"                          sh -c "! [ -e $W/pppoe-server ]"
[ $fails = 0 ] || { echo "$fails failed"; tail -30 "$W/serve.log"; exit 1; }
echo "All checks passed"
