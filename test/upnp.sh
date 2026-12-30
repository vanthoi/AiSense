#!/usr/bin/env bash
# Ports a program of the LAN opens with NAT-PMP, with real packets.
source "$(dirname "$0")/lib.sh"
command -v miniupnpd >/dev/null || { echo "miniupnpd is required (or NFT_ROOT)"; exit 1; }

# ask protocol(1=UDP,2=TCP) inside outside: prints the result code and the port
cat > "$W/pmp.py" <<'P'
import socket, struct, sys
op, inner, outer = map(int, sys.argv[1:4])
s = socket.socket(2, 2); s.settimeout(3)
s.sendto(struct.pack('!BBHHHI', 0, op, 0, inner, outer, 600), ('192.168.1.1', 5351))
r = s.recv(100); code = struct.unpack('!H', r[2:4])[0]
print(code, struct.unpack('!H', r[10:12])[0] if len(r) >= 12 else 0)
P
opened() { $I curl -s -m3 http://203.0.113.2:$1/ | grep -q hello; }
asks()   { $L python3 "$W/pmp.py" 2 $1 $2 | grep -q "^0 $2$"; }

trap 'echo "FAIL at $LINENO"; tail -15 "$W/serve.log"; cat "$W/s.json" | head -c 300' ERR
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }
echo "-- UPnP"
no "closed before anything"                    opened 5000
no "nobody answers while it is off"            asks 80 5000
put "c['upnp']=dict(pcp=True,interfaces=['lan'],rules=['deny 6000 192.168.1.0/24 1-65535'])" >/dev/null; apply; sleep 1
ok "the program opens a port"                  asks 80 5000
ok "and the Internet reaches it"               opened 5000
no "a port a rule denies stays closed"         asks 80 6000
ok "written down for the status page"          grep -q "^TCP:5000:192.168.1.50:80:" /run/aisense/upnp.leases
put "c['rules'].append(dict(id='r9',enabled=True,interface='lan',action='pass',proto='tcp',src='lan:net',src_port='',dst='any',dst_port='81',log=False,description='x'))" >/dev/null; apply; sleep 0.5
ok "applying other settings keeps it open"     opened 5000
api POST upnp/clear >/dev/null; sleep 1
no "close all closes it"                       opened 5000
ok "and it can be opened again"                asks 80 5000
put "c.pop('upnp')" >/dev/null; apply; sleep 0.5
no "switched off, the port is closed"          opened 5000
no "and nothing listens"                       asks 80 5000

[ $fails = 0 ] || { echo "$fails failed"; tail -30 "$W/serve.log"; exit 1; }
echo "All checks passed"
