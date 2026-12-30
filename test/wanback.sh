#!/usr/bin/env bash
# Two WANs: what is left behind after flapping, a new gateway and an undo.
WAN2=1
. "$(dirname "$0")/lib.sh"
for x in inet inet2; do for a in 1.1.1.1 8.8.8.8; do ip -n $x addr add $a/32 dev lo; done; done
ip -n inet2 addr add 198.51.100.8/24 dev eth0
apply() { api POST apply && api POST confirm; }
until_() { local n; for n in $(seq "$1"); do "${@:2}" && return; sleep 0.25; done; return 1; }
state() { api GET gateways | python3 -c "import json,sys; v=json.load(sys.stdin); w={x['id']:x['v4'] for x in v['wans']}; sys.exit(not ($1))"; }
rules() { ip rule; ip -6 rule; }
all() { rules; for t in $(seq 100 134); do echo "table $t: $(ip route show table $t 2>/dev/null)"; done; ip route show metric 77; nft -s list table inet aisense | grep -E 'mark|chain|r:|f:|masquerade'; }
same() { all > "$W/now"; diff "$W/$1" "$W/now"; }
R1="dict(id='g1',enabled=True,interface='lan',action='pass',proto='any',src='any',src_port='',dst='8.8.8.8',dst_port='',log=False,description='',gateway='gw1',gateway_strict=True)"
two="c['interfaces'][0]['health']=dict(down=6); c['interfaces'][2]['health']=dict(down=6); c['rules'].insert(0,$R1); c['routing']=dict(groups=[dict(id='gw1',name='Both',members=[dict(wan='wan',tier=1),dict(wan='wan2',tier=1)])],static=[dict(id='s1',network='10.9.0.0/24',via='192.168.1.50')])"
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
put "$two" >/dev/null; apply >/dev/null
ok "both WANs work"                          until_ 20 state "w['wan']['state']==w['wan2']['state']=='up' and w['wan2']['pinged']"
sleep 1.5; all > "$W/two"

echo "-- short losses"
for _ in 1 2 3; do ip -n inet addr del 1.1.1.1/32 dev lo; ip -n inet addr del 8.8.8.8/32 dev lo; sleep 2.2; ip -n inet addr add 1.1.1.1/32 dev lo; ip -n inet addr add 8.8.8.8/32 dev lo; sleep 1.5; done
ok "losing two pings again and again changes nothing" state "w['wan']['state']=='up' and w['wan']['loss']>0 and not any(e['name']=='WAN' for e in v['events'])"

echo "-- the second WAN flaps"
for _ in 1 2 3 4 5; do ip -n inet2 link set eth0 down; sleep 0.6; ip -n inet2 link set eth0 up; sleep 0.6; done
ok "not used while it is unsteady"           state "w['wan2']['state']=='down'"
ok "steady again"                            until_ 48 state "w['wan2']['state']=='up'"
sleep 1.2; ok "rules and tables are exactly as before" same two
no "no priority exists twice"                sh -c "(ip rule | cut -d: -f1 | sort | uniq -d; ip -6 rule | cut -d: -f1 | sort | uniq -d) | grep ."

echo "-- new gateway"
ip route del default via 198.51.100.9 dev wan2; ip route add default via 198.51.100.8 dev wan2 metric 3000
ok "tables follow"                           until_ 12 sh -c "ip route show table 102 | grep -q 198.51.100.8 && ip route show table 133 | grep -q 198.51.100.8"
no "the old one is nowhere"                  sh -c "ip route show table all | grep -q 198.51.100.9"
no "still no priority twice"                 sh -c "ip rule | cut -d: -f1 | sort | uniq -d | grep ."
ip route del default via 198.51.100.8 dev wan2; ip route add default via 198.51.100.9 dev wan2 metric 3000; until_ 12 same two >/dev/null

echo "-- undo"
put "c['interfaces']=c['interfaces'][:2]; c['routing']={}; c['rules']=c['rules'][1:]" >/dev/null; api POST apply >/dev/null
ok "WAN2 removed on trial"                   until_ 12 sh -c "! ip rule | grep -q '^1[0-3][0-9][0-9]:' && [ -z \"\$(ip route show metric 77)\" ]"
api POST rollback >/dev/null
ok "undo brings back rules, tables, static route and marks" until_ 40 same two
ok "traffic flows"                           $L ping -c1 -W1 1.1.1.1
# The other direction, WAN2 added and undone, needs real cards: dev/wansback.py
[ $fails = 0 ] || { echo "$fails failed"; diff "$W/two" "$W/now" | head -20; cat "$W/serve.log"; exit 1; }
echo "All checks passed"
