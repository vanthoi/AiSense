#!/usr/bin/env bash
# The advanced firewall settings with real packets.
source "$(dirname "$0")/lib.sh"

trap 'echo "FAIL at $LINENO"; tail -15 "$W/serve.log"' ERR
cp /etc/hosts "$W/hosts"; echo "203.0.113.9 shop.example" >> "$W/hosts"; mount --bind "$W/hosts" /etc/hosts
# A TFTP server answers from a port of its own; this one does the same.
cat > "$W/tftpd.py" <<'P'
import socket
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.bind(("0.0.0.0", 69))
while True:
    _, who = s.recvfrom(512)
    socket.socket(socket.AF_INET, socket.SOCK_DGRAM).sendto(b"data", who)
P
cat > "$W/tftp.py" <<'P'
import socket
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.settimeout(2)
s.sendto(b"\x00\x01file\x00octet\x00", ("203.0.113.9", 69)); s.recvfrom(512)
P
# Prints the don't-fragment flag and the ID of one packet as it arrives.
cat > "$W/sniff.py" <<'P'
import socket, struct
s = socket.socket(socket.AF_PACKET, socket.SOCK_DGRAM, socket.htons(0x0800)); s.settimeout(5)
while True:
    p = s.recv(2000)
    if p[9] == 17 and struct.unpack("!H", p[22:24])[0] == 9999:
        print((p[6] >> 6) & 1, struct.unpack("!H", p[4:6])[0]); break
P
send='import socket; s=socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.setsockopt(socket.IPPROTO_IP, 10, 2); s.sendto(b"x", ("203.0.113.9", 9999))'
# header: prints "DF ID" of a packet the LAN sends out
header() { $I timeout 6 python3 "$W/sniff.py" > "$W/head" & p=$!; sleep 0.7; $L python3 -c "$send"; wait $p; cat "$W/head"; }
(exec $I python3 "$W/tftpd.py") >/dev/null 2>&1 &
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; sleep 0.5; }
web() { $L curl -s -m3 http://203.0.113.9/ | grep -q hello; }
sys() { [ "$(cat /proc/sys/net/netfilter/nf_conntrack_$1)" = "$2" ]; }

echo "-- names in aliases"
ok "the web is open"                                    web
put "c['aliases']=[dict(name='shop',type='address',values=['shop.example'],description='')]; c['rules'].insert(0,dict(id='s1',enabled=True,interface='lan',action='reject',proto='any',src='any',src_port='',dst='@shop',dst_port='',log=False,description='shop'))" >/dev/null; apply
ok "a rule with the name stops it once looked up"       timeout 20 sh -c "while $L curl -s -m2 -o /dev/null http://203.0.113.9/; do sleep 1; done"
ok "the set holds the address"                          sh -c "nft list set inet aisense a4_shop | grep -q 203.0.113.9"
put "c['rules']=c['rules'][1:]; c['aliases']=[]" >/dev/null; apply

echo "-- connection timeouts"
ok "normal to begin with"                               sys udp_timeout_stream 120
put "c['advanced']=dict(optimization='aggressive')" >/dev/null; apply
ok "short ones are set"                                 sys udp_timeout_stream 60
put "c['advanced']=dict(optimization='aggressive',udp_idle=200)" >/dev/null; apply
ok "a number of one's own wins"                         sys udp_timeout_stream 200
put "c['advanced']=dict()" >/dev/null; apply
ok "and normal again"                                   sys udp_timeout_stream 120

echo "-- packets"
read -r df id <<<"$(header)"
ok "as sent: don't-fragment is set"                     test "$df" = 1
no "without the proxy TFTP gets no answer"              $L python3 "$W/tftp.py"
put "c['advanced']=dict(tftp=['lan'],clear_df=True,random_id=True,same_interface=True)" >/dev/null; apply
if grep -q '^nf_nat_tftp ' /proc/modules; then # a namespace cannot load it
    ok "with the proxy TFTP works"                      $L python3 "$W/tftp.py"
else
    echo "skip  TFTP through the proxy: the module nf_nat_tftp is not loaded"
fi
read -r df id1 <<<"$(header)"; read -r _ id2 <<<"$(header)"
ok "don't-fragment is removed"                          test "$df" = 0
ok "the IDs are made up"                                test "$id1" != "$id2"
ok "the web still works"                                web
ok "same-interface traffic is let through"              sh -c "nft list chain inet aisense forward | grep -q 'same interface'"
put "c['advanced']=dict()" >/dev/null; apply
no "proxy off again"                                    $L python3 "$W/tftp.py"

[ $fails = 0 ] || { echo "$fails failed"; tail -30 "$W/serve.log"; exit 1; }
echo "All checks passed"
