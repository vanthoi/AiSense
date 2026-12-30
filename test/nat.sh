#!/usr/bin/env bash
# NAT reflection, 1:1 and outbound NAT with real packets.
LAN2=1
source "$(dirname "$0")/lib.sh"

trap 'echo "FAIL at $LINENO"; tail -15 "$W/serve.log"; cat "$W/s.json" | head -c 300' ERR
$L2 ip route add default via 192.168.2.1
ip addr add 203.0.113.5/24 dev wan0 # the virtual IP, set by networkd on a real machine
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; sleep 0.5; }
get()  { ip netns exec $1 curl -s -m3 http://$2/ | grep -q hello; }
# seen: the address the Internet sees a LAN machine come from
seen() { $L curl -s -m3 -o /dev/null http://203.0.113.9/ && tail -1 "$W/inet.log" | cut -d' ' -f1; }
from() { [ "$(seen)" = "$1" ]; }

echo "-- NAT reflection"
put "c['port_forwards']=[dict(id='f1',enabled=True,interface='wan',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='80',description='web')]" >/dev/null; apply
ok "the port is open from the Internet"                 get inet 203.0.113.2:8080
no "without reflection a LAN cannot use the outside address" get lan2 203.0.113.2:8080
put "for f in c['port_forwards']: f['reflection']=True" >/dev/null; apply
ok "with it another LAN can"                            get lan2 203.0.113.2:8080
ok "and the network of the server too"                  get lan 203.0.113.2:8080
ok "the server's own address still works"               get lan 192.168.1.50:80
ok "AiSense's page on the LAN is not taken over"        $L curl -sk -m3 -o /dev/null https://192.168.1.1:8443/

echo "-- firewall log: blocked packets reach the page and a file of their own"
get inet 203.0.113.2:4444 || true
logged() { sleep 2; api GET 'logs?minutes=60' | tee "$W/log.json" | grep -q '"dst_port":4444' || { head -c 300 "$W/log.json" >&2; false; }; }
if logged; then echo "ok    a blocked connection is shown in the firewall log"; else echo "FAIL  shown in the log"; fails=$((fails+1)); fi
sleep 7 # written every 5 seconds
ok "and written to the log file"                        grep -q "aisense:block:default:IN=wan0 .*DPT=4444 SYN" "$W/state/log/filter.log"

echo "-- NAT 1:1"
put "c['interfaces'][0].update(mode='static',address='203.0.113.2/24',gateway='203.0.113.9'); c['port_forwards']=[]; c['virtual_ips']=[dict(interface='wan',address='203.0.113.5/24')]; c['nat']=dict(one_to_one=[dict(reflection=True,id='o1',enabled=True,interface='wan',external='203.0.113.5',internal='192.168.1.50',description='x')])" >/dev/null; apply; sleep 1
ok "the machine goes out with its own address"          from 203.0.113.5
no "nothing is opened by the mapping alone"             get inet 203.0.113.5
put "c['rules'].append(dict(id='w1',enabled=True,interface='wan',action='pass',proto='tcp',src='any',src_port='',dst='192.168.1.50',dst_port='80',log=False,description='in'))" >/dev/null; apply
ok "a WAN rule lets the Internet in"                    get inet 203.0.113.5
no "a LAN without rules does not"                       get lan2 203.0.113.5
put "c['rules'].append(dict(id='l2',enabled=True,interface='lan2',action='pass',proto='any',src='lan2:net',src_port='',dst='any',dst_port='',log=False,description='LAN2'))" >/dev/null; apply
ok "a LAN reaches it on the outside address"            get lan2 203.0.113.5
ok "the machine itself too"                             get lan 203.0.113.5

echo "-- outbound NAT"
put "c['nat']=dict(); c['rules']=c['rules'][:1]" >/dev/null; apply
ok "automatic: the address of the WAN"                  from 203.0.113.2
put "c['nat']=dict(outbound='off')" >/dev/null; apply
ok "off: not translated"                                from 192.168.1.50
r="dict(id='n1',enabled=True,interface='wan',src='lan:net',dst='any',to='203.0.113.5',description='x')"
put "c['nat']=dict(outbound='manual',rules=[$r])" >/dev/null; apply
ok "manual: the address the rule names"                 from 203.0.113.5
put "c['nat']=dict(outbound='hybrid',rules=[dict(id='n2',enabled=True,interface='wan',src='lan:net',dst='203.0.113.9',no_nat=True,description='x'),$r])" >/dev/null; apply
ok "a rule not to translate comes first"                from 192.168.1.50
put "c['nat']=dict(outbound='hybrid',rules=[dict(id='n3',enabled=True,interface='wan',src='192.168.9.0/24',dst='any',description='x')])" >/dev/null; apply
ok "hybrid: what no rule matches is automatic"          from 203.0.113.2

echo "-- floating rules"
put "c['nat']=dict(); c['port_forwards']=[dict(id='f1',enabled=True,interface='wan',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='80',description='web')]" >/dev/null; apply
f() { put "c['rules']=c['rules'][:1]+[dict(id='f9',enabled=True,interface='float',action='block',proto='tcp',src_port='',log=False,description='x',$1)]" >/dev/null; apply; }
f "src='any',dst='203.0.113.9',dst_port='80',ifaces=['lan']"
no "a floating rule coming in stops what a LAN rule allows" $L curl -s -m3 http://203.0.113.9/
f "src='any',dst='any',dst_port='80',ifaces=['wan']"
no "and comes before an opened port"                    get inet 203.0.113.2:8080
f "src='any',dst='203.0.113.9',dst_port='80',out=True"
no "going out: forwarded traffic is stopped"            $L curl -s -m3 http://203.0.113.9/
no "and AiSense's own"                                  curl -s -m3 http://203.0.113.9/
ok "other ports still go out"                           curl -s -m3 http://203.0.113.9:8081/
ok "and its own page still answers the LAN"             $L curl -sk -m3 -o /dev/null https://192.168.1.1:8443/

[ $fails = 0 ] || { echo "$fails failed"; tail -30 "$W/serve.log"; exit 1; }
echo "All checks passed"
