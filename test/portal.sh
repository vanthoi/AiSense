#!/usr/bin/env bash
# The captive portal with a real client: held, sent to the page, signed in.
source "$(dirname "$0")/lib.sh"

trap 'echo "FAIL at $LINENO"; tail -15 "$W/serve.log"' ERR
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; sleep 0.5; }
web()  { $L curl -s -m3 http://203.0.113.9/ | grep -q '^hello'; }
page() { $L curl -s -m5 "$@"; }
P=http://192.168.1.1:8002
post() { page -X POST -H "Origin: $P" "$P/$1" "${@:2}"; }
# asks a name server that does not exist: only the redirect can answer
dns()  { $L timeout 4 python3 -c 'import socket; s=socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.settimeout(3); s.sendto(bytes.fromhex("123401000001000000000000")+b"\x07aisense\x00\x00\x01\x00\x01", ("203.0.113.9", 53)); s.recvfrom(512)'; }

ok "the web is open before"                       web
put "c['portal']=dict(enabled=True,interfaces=['lan'],accept=True,vouchers=True,accounts=True,terms='Be nice.',title='Guests',allow_to=['203.0.113.9/32'])" >/dev/null; apply
ok "an open address needs no sign-in"             web
put "c['portal']['allow_to']=[]" >/dev/null; apply
no "a device that has not signed in gets nowhere" web
ok "names are answered, whichever server is asked" dns
ok "a web request is sent to the page"            sh -c "$L curl -s -m5 -o /dev/null -w '%{http_code} %{redirect_url}' http://203.0.113.9/ | grep -q '302 $P/'"
ok "the page shows the terms"                     sh -c "$L curl -s -m5 $P/ | grep -q 'Be nice.'"
ok "the terms have to be accepted"                sh -c "$L curl -s -m5 -X POST $P/login -d how=accept | grep -q 'accept the terms first'"
no "still held"                                   web
post login -d how=accept -d agree=on >/dev/null
ok "after accepting the way is open"              web
no "names go where the device sends them again"   dns
ok "the page says until when"                     sh -c "$L curl -s -m5 $P/ | grep -q 'connected until'"
ok "it is on the list"                            sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/portal | grep -q '\"how\":\"accept\"'"
put "c['log_default_deny']=False" >/dev/null; apply
ok "still in after new rules are loaded"          web
ok "another site cannot sign it out"              sh -c "$L curl -s -m5 -o /dev/null -w '%{http_code}' -X POST -H 'Origin: http://evil.example' $P/logout | grep -q 403"
post logout >/dev/null
no "signed out is held again"                     web

api POST portal/vouchers -d '{"Count":2,"Hours":2,"Note":"room"}' >/dev/null
codes=$(api GET portal | python3 -c "import json,sys; print(' '.join(v['code'] for v in json.load(sys.stdin)['vouchers']))"); set -- $codes
ok "a wrong code is refused"                      sh -c "$L curl -s -m5 -X POST $P/login -d how=voucher -d code=aaaaa-aaaaa | grep -q 'unknown, used up'"
post login -d how=voucher -d code="${1^^}" >/dev/null
ok "a voucher lets in, however it is typed"       web
mac=$(api GET portal | python3 -c "import json,sys; print(json.load(sys.stdin)['guests'][0]['mac'])")
api DELETE "portal/guests/$mac" >/dev/null
no "the admin signed it out"                      web
post login -d how=voucher -d code="$1" >/dev/null
ok "the same device may use its code again"       web
api DELETE "portal/vouchers/$1" >/dev/null
no "deleting the voucher signs it out"            web

api POST users -d '{"name":"guest1","password":"guest-password-1","enabled":true,"access":["portal"]}' >/dev/null
api POST users -d '{"name":"staff1","password":"staff-password-1","enabled":true,"access":["web-view"]}' >/dev/null
ok "a user without the right is refused"          sh -c "$L curl -s -m9 -X POST $P/login -d how=account -d user=staff1 -d password=staff-password-1 | grep -q 'wrong user name'"
ok "the main account is not for guests"           sh -c "$L curl -s -m9 -X POST $P/login -d how=account -d user=admin -d password=e2e-password | grep -q 'wrong user name'"
post login -d how=account -d user=guest1 -d password=guest-password-1 >/dev/null
ok "a guest account lets in"                      web
post logout >/dev/null
for k in 1 2 3 4 5 6; do post login -d how=voucher -d code=zzzzz-zzzz$k >/dev/null; done
ok "guessing is stopped"                          sh -c "$L curl -s -m5 -X POST $P/login -d how=voucher -d code=$2 | grep -q 'too many wrong'"
own="<h1>Cafe {{title}}</h1>{{message}}{{forms}}<script>x()</script>"
put "c['portal'].update(custom=True,html='$own',title='<b>{{forms}}')" >/dev/null
ok "the preview shows the saved page"             sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/portal/preview | grep -q '<h1>Cafe &lt;b&gt;{{forms}}</h1>'"
curl -sk -b $W/jar -D "$W/head" -o /dev/null https://127.0.0.1:8443/api/portal/preview
ok "the preview is locked in"                     grep -Eiq '^content-security-policy: .*; sandbox.?$' "$W/head"
ok "and has that one policy only"                 test "$(grep -ci '^content-security-policy' "$W/head")" = 1
no "no preview without signing in"                curl -sk --fail https://127.0.0.1:8443/api/portal/preview
apply
ok "guests see the admin's page"                  sh -c "$L curl -s -m5 $P/ | grep -q 'Cafe &lt;b&gt;'"
ok "with the boxes to sign in"                    sh -c "$L curl -s -m5 $P/ | grep -q 'class=\"voucher\"'"
ok "scripts are forbidden to it"                  sh -c "$L curl -s -m5 -D - -o /dev/null $P/ | grep -i content-security | grep -q \"default-src 'none'\""
put "c['portal']['html']='nothing here'" >"$W/bad" 2>&1 || true
ok "a page without the boxes is refused"          grep -q "needs {{forms}}" "$W/bad"
put "c['portal'].update(custom=False,title='Guests')" >/dev/null; apply
put "c['portal']['allow_macs']=['$mac']" >/dev/null; apply
ok "a device always let through needs nothing"    web
put "c['portal']=dict()" >/dev/null; apply
ok "portal off: the web is open"                  web
no "portal off: no rules of it remain"            nft list chain inet aisense portal

[ $fails = 0 ] || { echo "$fails failed"; tail -30 "$W/serve.log"; exit 1; }
echo "All checks passed"
