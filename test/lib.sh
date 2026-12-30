# Shared by the kernel tests: LAN client <-> AiSense <-> "Internet" in
# unprivileged namespaces. Source it first; it starts the script again inside.
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -n "${NFT_ROOT:-}" ]; then
    export PATH="$NFT_ROOT/usr/sbin:$PATH" LD_LIBRARY_PATH="$NFT_ROOT/usr/lib/x86_64-linux-gnu"
fi
if [ -z "${INSIDE:-}" ]; then
    command -v nft >/dev/null && command -v dnsmasq >/dev/null || { echo "nft and dnsmasq are required (or NFT_ROOT)"; exit 1; }
    INSIDE=1 exec unshare -Urnm --pid --fork --kill-child --mount-proc "$0"
fi

mount -t tmpfs none /run
W=$(mktemp -d); trap 'rm -rf "$W"' EXIT
trap 'echo "FAIL  stopped at line $LINENO: $BASH_COMMAND"; tail -5 "$W/serve.log"' ERR
mkdir -p "$W/bin" "$W/state" "$W/www"; echo hello > "$W/www/index.html"
fails=0
ok()   { if "${@:2}" >/dev/null 2>&1; then echo "ok    $1"; else echo "FAIL  $1"; fails=$((fails+1)); fi; }
no()   { if "${@:2}" >/dev/null 2>&1; then echo "FAIL  $1"; fails=$((fails+1)); else echo "ok    $1"; fi; }

# Stand-ins for the two system services; everything else is real.
cat > "$W/bin/systemctl" <<S
#!/bin/sh
case "\$*" in *aisense-upnp*)
  u=\$(cat $W/upnp.pid 2>/dev/null) && kill \$u 2>/dev/null && sleep 0.3
  [ "\$1" = stop ] || miniupnpd -f $W/miniupnpd.conf -P $W/upnp.pid
  exit 0;; esac
case "\$*" in *aisense-igmp*)
  u=\$(cat $W/igmp.pid 2>/dev/null) && kill \$u 2>/dev/null && sleep 0.3
  [ "\$1" = stop ] || { igmpproxy -n $W/igmpproxy.conf >$W/igmp.log 2>&1 & echo \$! > $W/igmp.pid; }
  [ "\$1" != is-active ] || true
  exit 0;; esac
case "\$*" in *aisense-ipsec*)
  u=\$(cat $W/ipsec.pid 2>/dev/null) && kill \$u 2>/dev/null && sleep 1
  rm -f /etc/swanctl/conf.d/* /etc/swanctl/x509ca/* /etc/swanctl/x509/* /etc/swanctl/private/* /run/charon.*
  [ "\$1" = stop ] && exit 0
  cp $W/ipsec/aisense.conf /etc/swanctl/conf.d/
  [ -f $W/ipsec/ca.pem ] && cp $W/ipsec/ca.pem /etc/swanctl/x509ca/aisense-ca.pem && cp $W/ipsec/server.pem /etc/swanctl/x509/aisense.pem && cp $W/ipsec/key.pem /etc/swanctl/private/aisense.pem
  charon-systemd >$W/ipsec.log 2>&1 & echo \$! > $W/ipsec.pid
  sleep 1; swanctl --load-all --noprompt >$W/swanctl.log 2>&1
  exit 0;; esac
case "\$*" in *aisense-openvpn-client@*)
  for n; do :; done; n=\${n#*@}
  u=\$(cat $W/ovc-\$n.pid 2>/dev/null) && kill \$u 2>/dev/null && sleep 0.5
  [ "\$1" = stop ] || { openvpn --config $W/openvpn-clients/\$n.conf >$W/ovc-\$n.log 2>&1 & echo \$! > $W/ovc-\$n.pid; }
  exit 0;; esac
case "\$*" in *aisense-openvpn*)
  u=\$(cat $W/ovpn.pid 2>/dev/null) && kill \$u 2>/dev/null && sleep 0.5
  case "\$1" in stop|is-active) ;; *) mkdir -p /run/aisense-openvpn; openvpn --config $W/openvpn/server.conf >$W/ovpn.log 2>&1 & echo \$! > $W/ovpn.pid;; esac
  exit 0;; esac
p=\$(cat $W/dns.pid 2>/dev/null) && kill \$p 2>/dev/null
for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do [ -n "\$p" ] && kill -0 \$p 2>/dev/null || break; sleep 0.1; done
exec dnsmasq -C $W/dnsmasq.conf --user=root --group= --pid-file=$W/dns.pid --dhcp-leasefile=$W/leases
S
printf '#!/bin/sh\nexit 0\n' > "$W/bin/systemd-run"; 
cat > "$W/bin/systemd-creds" <<'S'
#!/bin/sh
[ "$1" = encrypt ] && exec base64
for p; do [ -f "$p" ] && exec base64 -d "$p"; done; exec base64 -d
S
chmod +x "$W"/bin/*; export PATH="$W/bin:$PATH"

ip link set lo up
for n in lan inet; do ip netns add $n; ip -n $n link set lo up; done
ip link add lan0 address 02:00:00:00:00:02 type veth peer name eth0 netns lan
ip link add wan0 address 02:00:00:00:00:01 type veth peer name eth0 netns inet
ip addr add 192.168.1.1/24 dev lan0; ip addr add 203.0.113.2/24 dev wan0
ip link set lan0 up; ip link set wan0 up
ip -n lan addr add 192.168.1.50/24 dev eth0; ip -n lan link set eth0 up; ip -n lan route add default via 192.168.1.1
ip -n inet addr add 203.0.113.9/24 dev eth0; ip -n inet link set eth0 up
ip -n inet route add 192.168.1.0/24 via 203.0.113.2   # so an unfiltered path would be visible
sysctl -qw net.ipv4.ip_forward=1 net.ipv4.conf.all.arp_notify=1
L="ip netns exec lan"; I="ip netns exec inet"
(cd "$W/www"; exec $L python3 -m http.server 80) >/dev/null 2>&1 &
(cd "$W/www"; exec $I python3 -m http.server 80) >"$W/inet.log" 2>&1 &
(cd "$W/www"; exec $I python3 -m http.server 8081) >/dev/null 2>&1 &

cat > "$W/config.json" <<J
{"version":1,"hostname":"aisense","admin":{"user":"admin","password_hash":"$(dist/pwhash e2e-password)"},
"web":{"port":8443,"wan_admin":false},"dns":{"upstreams":["203.0.113.9"]},"log_default_deny":true,"aliases":[],"port_forwards":[],
"interfaces":[{"id":"wan","name":"WAN","device":"wan0","mac":"02:00:00:00:00:01","type":"wan","mode":"external","address":"","gateway":"","block_private":true,"dhcp":{"enabled":false,"start":"","end":"","lease":"","static":[]}},
{"id":"lan","name":"LAN","device":"lan0","mac":"02:00:00:00:00:02","type":"lan","mode":"static","address":"192.168.1.1/24","gateway":"","block_private":false,"dhcp":{"enabled":true,"start":"192.168.1.100","end":"192.168.1.200","lease":"12h","static":[]}}],
"rules":[{"id":"r0","enabled":true,"interface":"lan","action":"pass","proto":"any","src":"lan:net","src_port":"","dst":"any","dst_port":"","log":false,"description":"LAN"}]}
J
if [ -n "${LAN2:-}" ]; then # a second LAN, without services
    ip netns add lan2; ip -n lan2 link set lo up; ip link add lan1 address 02:00:00:00:00:03 type veth peer name eth0 netns lan2
    ip addr add 192.168.2.1/24 dev lan1; ip link set lan1 up; ip -n lan2 addr add 192.168.2.50/24 dev eth0; ip -n lan2 link set eth0 up; L2="ip netns exec lan2"
    python3 - "$W/config.json" <<'P'
import json, sys
c = json.load(open(sys.argv[1])); c["interfaces"].append(dict(id="lan2", name="LAN2", device="lan1", mac="02:00:00:00:00:03", type="lan", mode="static", address="192.168.2.1/24"))
json.dump(c, open(sys.argv[1], "w"))
P
fi
if [ -n "${WAN2:-}" ]; then # a second provider
    A2=198.51.100.2 G2=198.51.100.9; [ -z "${SAME:-}" ] || { A2=203.0.113.2 G2=203.0.113.9; }
    ip netns add inet2; ip -n inet2 link set lo up; ip link add wan2 address 02:00:00:00:00:04 type veth peer name eth0 netns inet2
    ip addr add $A2/24 dev wan2; ip link set wan2 up; ip -n inet2 addr add $G2/24 dev eth0; ip -n inet2 link set eth0 up; I2="ip netns exec inet2"
    ip route add default via 203.0.113.9 dev wan0; ip route add default via $G2 dev wan2 metric 3000
    python3 - "$W/config.json" <<'P'
import json, sys
c = json.load(open(sys.argv[1])); c["interfaces"].append(dict(id="wan2", name="WAN2", device="wan2", mac="02:00:00:00:00:04", type="wan", mode="external"))
json.dump(c, open(sys.argv[1], "w"))
P
fi
mkdir -p "$W/chrony/conf.d" "$W/chrony/sources.d"
dist/aisense serve -config "$W/config.json" -state "$W/state" -dnsmasq "$W/dnsmasq.conf" -netplan "$W/netplan.yaml" -networkd "$W/networkd" -pppoe "$W/peer" -resolved "$W/resolved.conf" -dns-block "$W/block.servers" -chrony "$W/chrony" -plugins "$W/plugins" -plugin-run "$W/pr" -tls "$W/tls" -leases "$W/leases" -socket "$W/run/core.sock" -web-user root >"$W/serve.log" 2>&1 &
dist/aisense web -socket "$W/run/core.sock" >"$W/web.log" 2>&1 &
C="curl -sk -m 2 --fail"
for _ in $(seq 50); do $C -o /dev/null https://127.0.0.1:8443/ && break; sleep 0.1; done

api() { curl -sk -m 20 --fail-with-body -b "$W/jar" -c "$W/jar" -X "$1" "https://127.0.0.1:8443/api/$2" "${@:3}"; }
# put <python expression editing c>
put() { api GET state > "$W/s.json"; python3 -c "
import json,sys; s=json.load(open('$W/s.json')); c=s['config']; exec(sys.argv[1]); json.dump(c,open('$W/c.json','w')); print(s['rev'])" "$1" > "$W/rev"
        api PUT "config?rev=$(cat "$W/rev")" -d @"$W/c.json"; }
T="inet aisense"; last() { api GET state | python3 -c "import json,sys; a=json.load(sys.stdin)['audit']; i=a['incidents']; print(len(i), a['ok'], i[0]['what'] if i else '', i[0]['fixed'] if i else '')"; }
n() { last | cut -d' ' -f1; }
R='dict(enabled=True,proto="tcp",src="any",src_port="",log=False,description="t"'
