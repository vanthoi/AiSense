#!/usr/bin/env bash
# What loses its permission is cut off; what does not goes on. Real connections.
LAN2=1
source "$(dirname "$0")/lib.sh"

trap 'echo "FAIL at $LINENO"; tail -15 "$W/serve.log"' ERR
$L2 ip route add default via 192.168.2.1
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; sleep 1; }

cat > "$W/echo.py" <<'P'
import socket, sys, threading, time
def serve(port):
    s = socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1); s.bind(("0.0.0.0", port)); s.listen()
    def one(c):
        while d := c.recv(100): c.sendall(d)
    while True: threading.Thread(target=one, args=(s.accept()[0],), daemon=True).start()
if sys.argv[1] == "serve": serve(int(sys.argv[2]))
# A connection that stays open and says every half second whether it still answers.
c = socket.create_connection((sys.argv[1], int(sys.argv[2])), 5); c.settimeout(1.5)
while True:
    try: c.sendall(b"x"); ok = c.recv(100) == b"x"
    except OSError: ok = False
    open(sys.argv[3], "w").write("up" if ok else "down"); time.sleep(0.5)
P
$I python3 "$W/echo.py" serve 7000 >/dev/null 2>&1 &
$L python3 "$W/echo.py" serve 7001 >/dev/null 2>&1 &
sleep 0.5
open_() { $2 python3 "$W/echo.py" $3 $4 "$W/$1" >/dev/null 2>&1 & sleep 1.2; }
is() { sleep 2; [ "$(cat "$W/$1")" = "$2" ]; }

put "c['rules'].append(dict(id='l2',enabled=True,interface='lan2',action='pass',proto='any',src='lan2:net',src_port='',dst='any',dst_port='',log=False,description='LAN2'))" >/dev/null; apply

for how in "deleted:c['rules']=[r for r in c['rules'] if r['id']!='r0']" "switched off:[r.update(enabled=False) for r in c['rules'] if r['id']=='r0']" "narrowed:[r.update(proto='udp') for r in c['rules'] if r['id']=='r0']"; do
    echo "-- the rule of LAN is ${how%%:*}"
    put "c['rules']=[r for r in c['rules'] if r['id']!='r0']; c['rules'].insert(0,dict(id='r0',enabled=True,interface='lan',action='pass',proto='any',src='lan:net',src_port='',dst='any',dst_port='',log=False,description='LAN'))" >/dev/null; apply
    open_ a "$L" 203.0.113.9 7000; open_ b "$L2" 203.0.113.9 7000
    ok "the connection of LAN is open"            is a up
    put "[r.update(description='renamed') for r in c['rules']]" >/dev/null; apply
    ok "renaming a rule cuts nothing"             is a up
    put "${how#*:}" >/dev/null; apply
    ok "the connection of LAN is cut"             is a down
    ok "that of LAN2 goes on"                     is b up
    ok "the admin page is still reachable"        $L curl -sk -m3 -o /dev/null https://192.168.1.1:8443/
    pkill -f "echo.py 203" || true
done

echo "-- a port forward is removed"
put "c['port_forwards']=[dict(id='f1',enabled=True,interface='wan',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='7001',description='echo')]" >/dev/null; apply
open_ f "$I" 203.0.113.2 8080; open_ b "$L2" 203.0.113.9 7000
ok "the connection from outside is open"          is f up
put "c['port_forwards']=[]" >/dev/null; apply
ok "it is cut"                                    is f down
ok "that of LAN2 goes on"                         is b up
echo "fails: $fails"; [ $fails = 0 ]
