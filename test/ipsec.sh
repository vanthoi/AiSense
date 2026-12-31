#!/usr/bin/env bash
# Real strongSwan on both ends: a site tunnel to another gateway, and a mobile
# client with user name and password.
source "$(dirname "$0")/lib.sh"
S="${NFT_ROOT:-}"
export PATH="$S/usr/sbin:$PATH"
[ -x "$S/usr/sbin/charon-systemd" ] || command -v charon-systemd >/dev/null || { echo "strongSwan is required (or NFT_ROOT)"; exit 1; }
# strongSwan looks in fixed places. /usr/lib and /etc hold mounts of their own,
# so each gets a copy made of links, with the unpacked files added.
# The copies live on a tmpfs of their own, not in $W, which is removed at the end.
mount -t tmpfs none /media; F=/media
farm() { # directory, name
    mkdir -p "$F/orig-$2" "$F/farm-$2"; mount --rbind "$1" "$F/orig-$2"
    for f in "$F/orig-$2"/* "$F/orig-$2"/.[!.]*; do [ -e "$f" ] || [ -L "$f" ] || continue; ln -s "$f" "$F/farm-$2/"; done
}
farm /etc etc; rm -rf "$F/farm-etc"/strongswan* "$F/farm-etc/swanctl"; mkdir "$F/farm-etc/swanctl"
if [ -n "$S" ]; then
    cp -a "$S"/etc/strongswan* "$F/farm-etc/"
    farm /usr/lib lib; rm -rf "$F/farm-lib/ipsec"; ln -s "$S/usr/lib/ipsec" "$F/farm-lib/ipsec"
    mount --rbind "$F/farm-lib" /usr/lib
fi
# charon logs to the journal; here it has to say it on the terminal.
printf 'charon-systemd {\n  journal {\n    default = -1\n  }\n  filelog {\n    stderr {\n      default = 1\n    }\n  }\n}\n' >> "$F/farm-etc/strongswan.conf"
mount --rbind "$F/farm-etc" /etc
swandirs='for d in conf.d x509ca x509 private x509aa x509ac x509crl pubkey rsa ecdsa bliss pkcs8 pkcs12; do mkdir -p /etc/swanctl/$d; done; mkdir -p /etc/swanctl/x509ocsp; echo "include conf.d/*.conf" >/etc/swanctl/swanctl.conf'
mount -t tmpfs none /etc/swanctl; sh -c "$swandirs"
ip route add default via 203.0.113.9 dev wan0
$I ip addr add 172.31.0.1/24 dev lo
api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }

# The other side, in a mount namespace of its own: /run and settings apart.
far() { # settings of swanctl
    printf '%s\n' "$1" > "$W/far.conf"
    [ ! -f "$W/far.pid" ] || { kill $(cat "$W/far.pid") 2>/dev/null || true; sleep 1; }
    $I unshare -m sh -c "mount -t tmpfs none /run; mount -t tmpfs none /etc/swanctl; $swandirs; cp $W/far.conf /etc/swanctl/conf.d/; [ ! -f $W/farca.pem ] || cp $W/farca.pem /etc/swanctl/x509ca/
        charon-systemd >$W/far.log 2>&1 & p=\$!; echo \$p >$W/far.pid; sleep 1; swanctl --load-all --noprompt >$W/farload.log 2>&1
        [ ! -f $W/go ] || swanctl --initiate --child net --timeout 8 >$W/init.log 2>&1; wait \$p" >/dev/null 2>&1 &
    sleep 2.5
}
tun() { $L curl -s -m2 http://172.31.0.1/ | grep -q hello; }
upto() { for _ in $(seq 20); do "$@" && return 0; sleep 0.4; done; return 1; }
site() { # key
    echo "connections { s { version=2
 remote_addrs=203.0.113.2
 proposals=aes256-sha256-modp2048
 local { auth=psk
 id=203.0.113.9 }
 remote { auth=psk }
 children { net { local_ts=172.31.0.0/24
 remote_ts=192.168.1.0/24
 esp_proposals=aes256-sha256-modp2048 } } } }
secrets { ike-1 { secret = \"$1\" } }"
}

echo "-- IPsec site to site"
put "c['ipsec']=dict(tunnels=[dict(id='s1',name='Office',peer='203.0.113.9',psk='shared-secret-1',remote=['172.31.0.0/24'])])" >/dev/null; apply
ok "keys are not sent to the page"            sh -c "! curl -sk -b $W/jar https://127.0.0.1:8443/api/state | grep -q shared-secret"
ok "nor written plainly to disk"              sh -c "! grep -q shared-secret $W/config.json"
no "nothing leaves unencrypted while down"    tun
far "$(site wrong-secret-99)"
no "a wrong key opens nothing"                upto tun
far "$(site shared-secret-1)"
ok "a machine at home reaches the other side" upto tun
ok "with its own address, not translated"     grep -q "^192.168.1.50" "$W/inet.log"
ok "the other side reaches a machine at home" $I curl -s -m3 --interface 172.31.0.1 http://192.168.1.50/
no "the admin page stays closed to them"      $I curl -sk -m2 -o /dev/null --interface 172.31.0.1 https://192.168.1.1:8443/
ok "the state is shown"                       sh -c "curl -sk -b $W/jar https://127.0.0.1:8443/api/ipsec | grep -q '\"state\":\"ESTABLISHED\"'"

echo "-- IPsec for phones and computers"
put "c['ipsec']=dict(mobile=dict(enabled=True,host='203.0.113.2',users=[dict(id='u1',name='lan',password='phone-pass-123')]))" >/dev/null; apply; sleep 1
api GET ipsec/client | python3 -c 'import json,sys; print(json.load(sys.stdin)["ca"])' > "$W/farca.pem"
touch "$W/go"
phone() { # password
    echo "connections { p { version=2
 vips=0.0.0.0
 remote_addrs=203.0.113.2
 local { auth=eap-mschapv2
 eap_id=lan }
 remote { auth=pubkey
 id=203.0.113.2 }
 children { net { remote_ts=192.168.1.0/24 } } } }
secrets { eap-1 { id=lan
 secret=\"$1\" } }"
}
home() { $I curl -s -m2 http://192.168.1.50/ | grep -q hello; }
$I ip route del 192.168.1.0/24
far "$(phone wrong-password)"
no "a wrong password is refused"              upto home
far "$(phone phone-pass-123)"
ok "the right one connects, certificate checked" upto home
ok "with an address from the VPN network"     sh -c "grep -q 10.79.0.1 $W/init.log $W/far.log"
put "c['ipsec']['mobile']['network6']='fd10:79::1/64'" >/dev/null; apply; sleep 1
far "$(phone phone-pass-123 | sed 's/vips=0.0.0.0/vips=0.0.0.0,::/; s|remote_ts=192.168.1.0/24|remote_ts=192.168.1.0/24,::/0|')"
ok "with IPv6 turned on it still connects"    upto home
ok "and is given an IPv6 address as well"     sh -c "grep -q 'fd10:79::' $W/init.log $W/far.log"
put "c['ipsec']['mobile']['host']=''" >/dev/null; apply; sleep 1
far "$(phone phone-pass-123)"
upto home || far "$(phone phone-pass-123)" # on a busy machine the daemon may not be ready for the first call
ok "with no address entered, WAN is used"     upto home
put "c.pop('ipsec')" >/dev/null; apply; sleep 1
far "$(phone phone-pass-123)"
no "switched off, nobody gets in"             home
kill $(cat "$W/far.pid") 2>/dev/null || true

[ $fails = 0 ] || { echo "$fails failed"; for f in ipsec swanctl far farload init; do echo "== $f"; tail -15 "$W/$f.log"; done; grep -i ipsec "$W/serve.log" | tail -5; exit 1; }
echo "All checks passed"
