#!/usr/bin/env bash
# An update of Ubuntu breaks nft: while running, at boot, and with the copy gone as well.
. "$(dirname "$0")/lib.sh"
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
boot() { dist/aisense firewall -config "$W/config.json" -state "$W/state"; }
in_()  { $I curl -s -m 1 -o /dev/null http://192.168.1.50/; }
out_() { $L curl -s -m 2 -o /dev/null http://203.0.113.9/; }
real=$(command -v nft); N="$W/state/rescue/nft"
ok "a copy of nft is made by itself"        sh -c "for _ in \$(seq 100); do [ -e $N/manifest.json ] && exit 0; sleep 0.1; done; exit 1"
ok "the copy uses its own libraries only"   sh -c "env -u LD_LIBRARY_PATH $N/ld-linux-x86-64.so.2 --library-path $N --list $N/nft | grep '=> /' | grep -vq '=> $N/' && exit 1 || exit 0"
echo "-- nft breaks while running"
printf '#!/bin/sh\necho "nft: symbol lookup error: undefined symbol" >&2; exit 127\n' > "$W/bin/nft"; chmod +x "$W/bin/nft"; hash -r
ok "traffic goes on"                         out_
put "c['rules'].insert(0,dict(id='x1',interface='lan',action='block',dst='203.0.113.9',dst_port='',**{**$R),'proto':'icmp'}))" >/dev/null
ok "a change can still be applied"           api POST apply
ok "and kept"                                api POST confirm
no "the new rule works"                      $L ping -c1 -W1 203.0.113.9
$real add rule $T input accept; api POST audit >/dev/null
no "changes from outside are still found"    sh -c "$real list table $T | grep -q '^\s*accept$'"
ok "the log says what happened"              grep -q "of Ubuntu does not work any more, using the copy" "$W/serve.log"
printf '#!/bin/sh\necho "syntax error" >&2; exit 1\n' > "$W/bin/nft"
put "c['rules'][0]['enabled']=False" >/dev/null
ok "also when nft starts but refuses good rules" api POST apply; api POST confirm >/dev/null
echo "-- boot"
$real delete table $T; ok "without rules the LAN is open (so the next checks mean something)" in_
ok "boot with a broken nft"                  boot
no "nothing comes in"                        in_
ok "the LAN has Internet"                    out_
$real delete table $T; mv "$N" "$N.gone"
no "boot with nft and the copy broken"       boot
no "nothing comes in then either"            in_
ok "WAN is kept off"                         grep -q always-down /run/systemd/network/00-aisense-closed.network
[ "$(cat /proc/sys/net/ipv4/ip_forward)" = 0 ] && echo "ok    nothing is forwarded" || { echo "FAIL  still forwarding"; fails=$((fails+1)); }
echo "-- repaired"
rm "$W/bin/nft"; hash -r; mv "$N.gone" "$N"; ok "boot" boot
ok "WAN comes back by itself"                sh -c 'for _ in $(seq 200); do [ -e /run/systemd/network/00-aisense-closed.network ] || exit 0; sleep 0.1; done; exit 1'
ok "traffic flows"                           out_
no "nothing comes in"                        in_
[ $fails = 0 ] || { echo "$fails failed"; tail -40 "$W/serve.log"; exit 1; }
echo "All checks passed"
