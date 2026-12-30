#!/usr/bin/env bash
# A real OpenVPN client on the "Internet" connects with the file AiSense gives.
source "$(dirname "$0")/lib.sh"
command -v openvpn >/dev/null || { echo "openvpn is required (or NFT_ROOT)"; exit 1; }
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }
client() { # id: connects and waits for the tunnel
    api GET openvpn/users/$1 | python3 -c 'import json,sys; print(json.load(sys.stdin)["text"])' > "$W/$1.ovpn"
    $I openvpn --config "$W/$1.ovpn" >"$W/$1.log" 2>&1 & echo $! > "$W/$1.pid"
    for _ in $(seq 60); do grep -q "Initialization Sequence Completed" "$W/$1.log" && return 0; sleep 0.25; done; return 1
}
stop() { kill $(cat "$W/$1.pid") 2>/dev/null || true; sleep 1; }
home() { $I $C http://192.168.1.50/ | grep -q hello; }

echo "-- OpenVPN"
put "c['openvpn']=dict(enabled=True,host='203.0.113.2',users=[dict(id='u1',name='Phone',access='home'),dict(id='u2',name='Laptop',access='home',disabled=True)])" >/dev/null; apply; sleep 1.5
ok "keys are not sent to the page"            sh -c "! curl -sk -b $W/jar https://127.0.0.1:8443/api/state | grep -q 'PRIVATE KEY'"
ok "nor written plainly to disk"              sh -c "! grep -q 'PRIVATE KEY' $W/config.json"
no "nothing at home without the VPN"          home
ok "the client connects with its file"        client u1
ok "and reaches a machine at home"            home
ok "the status says who is there"             grep -q "CLIENT_LIST,u1," <(sleep 11; cat /run/aisense-openvpn/status)
no "the admin page is closed to this user"    $I curl -sk -m2 -o /dev/null https://10.78.0.1:8443/
stop u1
put "c['openvpn']['users'][0]['disabled']=True" >/dev/null; apply; sleep 1.5
no "a user switched off is not let in"        client u1
stop u1
put "c['openvpn']['users'][0]['disabled']=False; c['openvpn']['users'][0]['admin']=True" >/dev/null; apply; sleep 1.5
ok "switched on again, the same file works"   client u1
ok "an administrator reaches the page"        $I curl -sk -m3 -o /dev/null https://10.78.0.1:8443/
stop u1
put "c['openvpn'].update(cipher='AES-256-CBC',digest='SHA512',tls_min='1.3',rekey=600)" >/dev/null; apply; sleep 1.5
ok "with the encryption chosen"                client u1
ok "which the tunnel really uses"              grep -qE "AES-256-CBC" "$W/u1.log"
ok "and TLS 1.3 only"                          grep -q "TLSv1.3" "$W/u1.log"
stop u1
put "c['openvpn']['proto']='tcp'" >/dev/null; apply; sleep 1.5
ok "over TCP as well"                         client u1
ok "and reaches home"                         home
stop u1
# A password besides the file.
put "c['openvpn']['proto']=''; c['openvpn']['users'][0].update(ask_password=True, password='open-sesame-42')" >/dev/null; apply; sleep 1.5
ok "the password is not kept as typed"         sh -c "! grep -rq open-sesame-42 $W/config.json $W/openvpn"
ok "nor sent to the page"                      sh -c "! curl -sk -b $W/jar https://127.0.0.1:8443/api/state | grep -qE 'open-sesame|pbkdf2'"
typed() { # password: connects with it
    api GET openvpn/users/u1 | python3 -c 'import json,sys; print(json.load(sys.stdin)["text"])' | sed "s|^auth-user-pass\$|auth-user-pass $W/pw|" > "$W/p.ovpn"
    printf 'Phone\n%s\n' "$1" > "$W/pw"
    $I openvpn --config "$W/p.ovpn" >"$W/u1.log" 2>&1 & echo $! > "$W/u1.pid"
    for _ in $(seq 40); do grep -q "Initialization Sequence Completed" "$W/u1.log" && return 0; sleep 0.25; done; return 1
}
no "a wrong password is refused"               typed wrong-password
stop u1
ok "the right one lets the user in"            typed open-sesame-42
stop u1
put "c['openvpn']['users'][0]['ask_password']=False" >/dev/null; apply; sleep 1.5
ok "switched off, the file alone will do"      client u1
stop u1
# IPv6 in the same tunnel.
put "c['openvpn']['proto']=''; c['openvpn']['address6']='fd10:78::1/64'" >/dev/null; apply; sleep 1.5
ok "connects with IPv6 turned on"              client u1
addr=$(python3 -c 'import json;print(json.load(open("'$W'/config.json"))["openvpn"]["users"][0]["ip"].split(".")[-1])')
ok "and is given its IPv6 address"             sh -c "$I ip -6 addr show | grep -q 'fd10:78::$addr/'"
ok "which reaches this firewall"               $I ping -6 -c1 -W2 fd10:78::1
ok "IPv4 works beside it"                      home
stop u1
put "c['openvpn']['users'][0]['family']='ipv4'" >/dev/null; apply; sleep 1.5
ok "a user with IPv4 only connects"            client u1
no "and gets no IPv6 address"                  sh -c "$I ip -6 addr show | grep -q 'fd10:78::'"
stop u1
put "c['openvpn']['users'][0].update(family='ipv6only', access='all')" >/dev/null; apply; sleep 1.5
ok "a user cut off from IPv4 connects"         client u1
no "and reaches nothing by IPv4"               home
ok "but IPv6 goes through"                     $I ping -6 -c1 -W2 fd10:78::1
stop u1
put "c.pop('openvpn')" >/dev/null; apply; sleep 0.5
no "switched off, nobody gets in"             client u1
stop u1

echo "-- to a server elsewhere"
# A plain OpenVPN server on the "Internet", with a network of its own behind it.
( cd "$W"
  openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 2 -subj /CN=ca -keyout ca.key -out ca.crt
  for n in srv cli; do u=serverAuth; [ $n = cli ] && u=clientAuth
    openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj /CN=$n -keyout $n.key -out $n.csr
    printf 'keyUsage=digitalSignature\nextendedKeyUsage=%s\n' $u > $n.ext
    openssl x509 -req -in $n.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 2 -extfile $n.ext -out $n.crt
  done ) >/dev/null 2>&1
printf '#!/bin/sh\n[ "$(sed -n 1p "$1")" = office ] && [ "$(sed -n 2p "$1")" = sekret-pass ]\n' > "$W/check"; chmod +x "$W/check"
$I ip addr add 172.31.0.1/32 dev lo
$I openvpn --dev ovs0 --dev-type tun --topology subnet --server 10.99.0.0 255.255.255.0 --port 1195 --proto udp4 --dh none --ca "$W/ca.crt" --cert "$W/srv.crt" --key "$W/srv.key" \
    --push "route 172.31.0.1 255.255.255.255" --push "redirect-gateway def1" --script-security 2 --auth-user-pass-verify "$W/check" via-file --keepalive 2 10 >"$W/far.log" 2>&1 & echo $! > "$W/far.pid"
{ printf 'client\ndev tun\nproto udp\nremote 203.0.113.9 1195\nremote-cert-tls server\nauth-user-pass\n'
  for p in ca:ca.crt cert:cli.crt key:cli.key; do echo "<${p%%:*}>"; cat "$W/${p#*:}"; echo "</${p%%:*}>"; done; } > "$W/far.ovpn"
far() { $L curl -s -m2 http://172.31.0.1/ | grep -q hello; }
link() { put "c['openvpn_clients']=[dict(id='c1',name='Office',user='office',password='$1',profile=open('$W/far.ovpn').read())]" >/dev/null; apply; }
upcheck() { for _ in $(seq 40); do far && return 0; sleep 0.25; done; return 1; }
no "the far network is out of reach without it" far
link wrong-pass; sleep 2
no "nor with a wrong password"                 far
link sekret-pass
ok "a machine at home reaches the far network" upcheck
ok "seen there as this firewall's VPN address"  grep -q "^10.99.0." "$W/inet.log"
no "the far server cannot take over the way out" sh -c "ip route | grep -q '^0.0.0.0/1'"
no "profile and password are not on disk plainly" grep -qE "sekret-pass|PRIVATE KEY" "$W/config.json"
no "nor sent to the page"                       sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/state | grep -qE 'sekret-pass|PRIVATE KEY'"
put "c['openvpn_clients'][0]['name']='Head office'" >/dev/null; apply
ok "blank profile and password are kept"        upcheck
put "c.pop('openvpn_clients')" >/dev/null; apply; sleep 1
no "removed, the way is closed"                 far
kill $(cat "$W/far.pid") 2>/dev/null || true

[ $fails = 0 ] || { echo "$fails failed"; tail -15 "$W/ovpn.log"; tail -15 "$W/u1.log"; tail -15 "$W/ovc-c1.log"; tail -15 "$W/far.log"; grep -i openvpn "$W/serve.log" | tail -8; exit 1; }
echo "All checks passed"
