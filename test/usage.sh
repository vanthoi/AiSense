#!/usr/bin/env bash
# The Internet traffic of every device is counted, with real packets.
source "$(dirname "$0")/lib.sh"
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }
head -c 3000000 /dev/urandom > "$W/www/big"
row() { api GET "usage?period=today" | python3 -c '
import json,sys
r=[x for x in json.load(sys.stdin)["rows"] if "192.168.1.50" in x["ips"]]
print(r[0]["down"] if r else 0, r[0]["up"] if r else 0, len(r))'; }
counted() { read down up n <<<"$(row)"; [ "$n" = 1 ] && [ "$down" -ge $1 ] && [ "$down" -lt $(($1 + 600000)) ] && [ "$up" -gt 0 ] && [ "$up" -lt 600000 ]; }
until_counted() { for _ in $(seq 40); do counted $1 && return 0; sleep 2; done; return 1; }

echo "-- traffic of the devices"
ok "the table that counts is loaded"         eval 'for _ in $(seq 20); do nft list table inet aisense_acct && break; sleep 0.5; done'
$L curl -s -m10 -o /dev/null http://203.0.113.9/big
# What the machine asks of the firewall itself is not Internet traffic.
$L curl -sk -m5 -o /dev/null https://192.168.1.1:8443/ || true
ok "a download is counted for the machine"   until_counted 3000000
put "c['hostname']='counting'" >/dev/null; apply
ok "new rules do not lose the count"         counted 3000000
$L curl -s -m10 -o /dev/null http://203.0.113.9/big
ok "and it goes on"                          until_counted 6000000
ok "its history is there"                    eval 'api GET "usage?device=$(api GET "usage?period=today" | python3 -c "import json,sys;print(json.load(sys.stdin)[\"rows\"][0][\"key\"])")" | grep -q "\"days\""'
api DELETE usage >/dev/null
ok "and it can be cleared"                   eval '[ "$(row)" = "0 0 0" ]'

[ $fails = 0 ] || { echo "$fails failed"; api GET "usage?period=today"; nft list table inet aisense_acct; grep -i traffic "$W/serve.log" | tail -8; exit 1; }
echo "All checks passed"
