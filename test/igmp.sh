#!/usr/bin/env bash
# Multicast from the "provider" reaches a machine that asked for it.
source "$(dirname "$0")/lib.sh"
command -v igmpproxy >/dev/null || { echo "igmpproxy is required (or NFT_ROOT)"; exit 1; }
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }
$I ip route add 224.0.0.0/4 dev eth0; $L ip route add 224.0.0.0/4 dev eth0

# A stream sent from another network than that of WAN, as IPTV often is.
$I ip addr add 10.9.9.9/32 dev eth0
ip route add default via 203.0.113.9 dev wan0
cat > "$W/send.py" <<'P'
import socket, time
s = socket.socket(2, 2); s.bind(('10.9.9.9', 0)); s.setsockopt(socket.IPPROTO_IP, socket.IP_MULTICAST_TTL, 8)
s.setsockopt(socket.IPPROTO_IP, socket.IP_MULTICAST_IF, socket.inet_aton('203.0.113.9'))
while True: s.sendto(b'tv', ('239.1.1.1', 5004)); time.sleep(0.2)
P
cat > "$W/watch.py" <<'P'
import socket
s = socket.socket(2, 2); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1); s.bind(('', 5004))
s.setsockopt(socket.IPPROTO_IP, socket.IP_ADD_MEMBERSHIP, socket.inet_aton('239.1.1.1') + socket.inet_aton('192.168.1.50'))
s.settimeout(6); print(s.recv(100).decode())
P
$I python3 "$W/send.py" & sleep 0.3
sees() { $L python3 "$W/watch.py" | grep -q tv; }

echo "-- IGMP proxy"
no "no stream while it is off"               sees
put "c['igmp']=dict(enabled=True,upstream='wan',downstream=['lan'],sources=['10.9.9.0/24'])" >/dev/null; apply; sleep 1
ok "the machine receives the stream"         sees
ok "the kernel says it passes it on"         grep -q . <(tail -n +2 /proc/net/ip_mr_cache)
put "c['igmp']['sources']=['10.1.0.0/16']" >/dev/null; apply; sleep 1
no "not from a network that was not named"   sees
put "c.pop('igmp')" >/dev/null; apply; sleep 0.5
no "switched off again"                      sees

[ $fails = 0 ] || { echo "$fails failed"; cat "$W/igmp.log"; grep -i igmp "$W/serve.log" | tail -8; exit 1; }
echo "All checks passed"
