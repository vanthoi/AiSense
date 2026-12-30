#!/usr/bin/env bash
# A certificate from a real ACME server (Pebble, of Let's Encrypt), the name
# proven with a DNS record on a test DNS server. No domain or Internet needed.
# Needs pebble and pebble-challtestsrv with their test certificates in $PEBBLE.
export PEBBLE="${PEBBLE:-$(cd "$(dirname "$0")/.." && pwd)/dev/acme}"
[ -x "$PEBBLE/pebble" ] || { echo "-- Let's Encrypt: skipped, no pebble in $PEBBLE"; exit 0; }
export SSL_CERT_FILE="$PEBBLE/pebble.minica.pem"
source "$(dirname "$0")/lib.sh"
cat > "$W/pebble.json" <<J
{"pebble":{"listenAddress":"127.0.0.1:14000","managementListenAddress":"127.0.0.1:15000","certificate":"$PEBBLE/cert.pem","privateKey":"$PEBBLE/key.pem","httpPort":5002,"tlsPort":5001,"ocspResponderURL":""}}
J
"$PEBBLE/pebble-challtestsrv" -dnsserver 127.0.0.1:8053 -management 127.0.0.1:8055 -doh "" -http01 "" -https01 "" -tlsalpn01 "" >"$W/dns.log" 2>&1 &
PEBBLE_VA_NOSLEEP=1 PEBBLE_WFE_NONCEREJECT=0 "$PEBBLE/pebble" -config "$W/pebble.json" -dnsserver 127.0.0.1:8053 >"$W/pebble.log" 2>&1 &
# The "DNS provider": sets the record on the test DNS server, and notes it.
cat > "$W/provider.py" <<'P'
import http.server, json, sys, urllib.parse, urllib.request
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(s):
        q = dict(urllib.parse.parse_qsl(urllib.parse.urlsplit(s.path).query))
        print(q["a"], q["n"], flush=True)
        body = {"host": q["n"] + "."}
        if q["a"] == "set": body["value"] = q["v"]
        if q.get("k") == "secret-token":
            urllib.request.urlopen("http://127.0.0.1:8055/%s-txt" % q["a"], json.dumps(body).encode()).read()
        s.send_response(200); s.end_headers(); s.wfile.write(b"OK")
    def log_message(s, *a): pass
http.server.HTTPServer(("127.0.0.1", 8056), H).serve_forever()
P
python3 "$W/provider.py" >"$W/provider.log" 2>&1 &
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }
st() { api GET letsencrypt 2>/dev/null | python3 -c "import json,sys; print(json.load(sys.stdin).get('$1',''))" 2>/dev/null; }
root() { curl -sk -m5 https://127.0.0.1:15000/roots/0 > "$W/root.pem" && curl -sk -m5 https://127.0.0.1:15000/intermediates/0 > "$W/inter.pem"; }
served() { root && curl -s -m3 --cacert "$W/root.pem" --resolve fw.example.test:8443:127.0.0.1 -o /dev/null https://fw.example.test:8443/; }
until_served() { for _ in $(seq 60); do served && return 0; sleep 2; done; return 1; }

echo "-- Let's Encrypt, against Pebble"
no "the page has its own certificate first"  served
A='dict(enabled=True,domain="fw.example.test",email="admin@example.test",provider="custom",token="secret-token",url="http://127.0.0.1:8056/?a={action}&n={name}&v={value}&k={token}",server="other",directory="https://127.0.0.1:14000/dir")'
put "c['acme']=$A" >/dev/null; apply
ok "the token is not sent to the page"       eval '! api GET state | grep -q secret-token'
ok "nor readable on disk"                    eval '! grep -rq secret-token "$W/config.json" "$W/state"'
api POST letsencrypt >/dev/null
ok "the page serves the new certificate"     until_served
ok "the DNS record was set and removed"      eval 'grep -q "^set _acme-challenge.fw.example.test" "$W/provider.log" && grep -q "^clear " "$W/provider.log"'
ok "its end is shown"                        eval '[ -n "$(st expires)" ] && [ -z "$(st error)" ]'
ok "the key is not readable where it is kept" eval '! grep -q "PRIVATE KEY" "$W/state/letsencrypt.json"'
ok "no certificate by hand meanwhile"        eval '! api POST certificate -d "{}"'
n=$(grep -c ^set "$W/provider.log"); api POST letsencrypt >/dev/null; sleep 3
ok "a good certificate is not asked again"   eval '[ $(grep -c ^set "$W/provider.log") = $n ]'
# The token is kept when the page sends it back empty.
put "c['acme']['domain']='other.example.test'; c['acme']['token']=''" >/dev/null; apply; api POST letsencrypt >/dev/null
for _ in $(seq 40); do [ "$(st domain)" = other.example.test ] && break; sleep 2; done
ok "another name gets its own"               eval '[ "$(st domain)" = other.example.test ] && [ -z "$(st error)" ] && [ -n "$(st expires)" ]'
sleep 3 # the page starts again with the new certificate
put "c['acme']['token']='wrong'; c['acme']['domain']='bad.example.test'" >/dev/null; apply; api POST letsencrypt >/dev/null
for _ in $(seq 60); do [ -n "$(st error)" ] && break; sleep 2; done
ok "a failed proof is explained"             eval '[ -n "$(st error)" ]'
ok "and the page keeps answering"            api GET state
put "c.pop('acme')" >/dev/null; apply
ok "off: certificates by hand again"         api POST certificate -d '{}'

[ $fails = 0 ] || { echo "$fails failed"; api GET letsencrypt; echo; grep -i "encrypt" "$W/serve.log" | tail -8; tail -15 "$W/pebble.log"; cat "$W/provider.log"; exit 1; }
echo "All checks passed"
