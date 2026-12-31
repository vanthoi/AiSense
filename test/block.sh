#!/usr/bin/env bash
# Block lists, with real packets and a list server on the "Internet".
. "$(dirname "$0")/lib.sh"

api POST login -d '{"User":"admin","Password":"e2e-password"}' >/dev/null
for a in 9.9.9.20 9.9.9.21 9.9.9.22; do $I ip addr add $a/32 dev lo; ip route add $a via 203.0.113.9; done
put "c['port_forwards'].append(dict(id='f1',enabled=True,interface='wan',proto='tcp',src='any',port='8080',target='192.168.1.50',target_port='80',description='web'))" >/dev/null
printf '; test list\n9.9.9.20 ; bad\n192.168.1.0/24\n10.0.0.0/8\n203.0.113.0/24\n' > "$W/www/bad.txt"
apply() { api POST apply >/dev/null && api POST confirm >/dev/null; }
status() { api GET blocklists | python3 -c "import json,sys; s=json.load(sys.stdin)['lists'][0]; print($1)"; }
till() { for _ in $(seq 150); do "$@" >/dev/null 2>&1 && return 0; sleep 0.2; done; return 1; }
out() { $L $C -o /dev/null "http://$1/"; }          # a machine of the LAN opens a page there
in_() { $I $C -o /dev/null --interface "$1" http://203.0.113.2:8080/; } # and from there to our port
listed() { nft list set inet aisense_block b4_a 2>/dev/null | grep "$1" >/dev/null; }

echo "-- block lists"
ok "before: everything is reachable"        out 9.9.9.20
no "a file address is refused"              put "c['blocklists']=dict(enabled=True,lists=[dict(id='a',name='x',url='file:///etc/passwd',kind='ip4')])"
no "text cannot get into the rules"         put "c['blocklists']=dict(enabled=True,lists=[dict(id='a } ; flush ruleset',name='x',url='http://203.0.113.9/bad.txt',kind='ip4')])"
ok "list added"                             put "c['blocklists']=dict(enabled=True,lists=[dict(id='a',name='Test list',url='http://203.0.113.9/bad.txt',kind='ip4')])"
ok "apply"                                  apply
ok "downloaded by itself"                   till listed 9.9.9.20
no "private networks of the list left out"  listed 192.168
ok "LAN cannot open a listed address"       bash -c "! $L $C -o /dev/null http://9.9.9.20/"
t0=$(date +%s%N); out 9.9.9.20 || true; ms=$(( ($(date +%s%N)-t0)/1000000 )); ok "and is told at once ($ms ms)" test $ms -lt 1000
no "a listed address cannot come in"        in_ 9.9.9.20
ok "other addresses can"                    in_ 9.9.9.21
ok "and LAN reaches them"                   out 9.9.9.21
ok "the WAN's own network is never blocked" out 203.0.113.9
ok "LAN still reaches the firewall"         $L $C -o /dev/null https://192.168.1.1:8443/
ok "blocked packets are counted"            test "$(status 's["blocked_in"]>0 and s["blocked_out"]>0')" = True
ok "count of addresses shown"               test "$(status 's["count"]')" = 2
api POST audit >/dev/null;                  ok "no false alarm" test "$(n)" = 0

put "c['blocklists']['allow']=[dict(value='9.9.9.20')]" >/dev/null; apply
ok "always allowed wins"                    out 9.9.9.20
ok "also from outside"                      in_ 9.9.9.20
put "c['blocklists'].pop('allow'); c['blocklists']['lists'][0]['direction']='in'" >/dev/null; apply
ok "incoming only: LAN may go there"        out 9.9.9.20
no "but it may not come in"                 in_ 9.9.9.20
put "c['blocklists']['lists'][0].pop('direction')" >/dev/null; apply

printf '9.9.9.21\n' > "$W/www/bad.txt"
ok "download by hand"                       api POST blocklists/a/update
ok "the new address is blocked"             bash -c "! $L $C -o /dev/null http://9.9.9.21/"
ok "the old one is free"                    out 9.9.9.20
echo '<html>not found</html>' > "$W/www/bad.txt"
no "a damaged list is refused"              api POST blocklists/a/update
ok "and the good copy stays"                listed 9.9.9.21
ok "with the reason shown"                  test "$(status 'bool(s["error"]) and s["count"]==1')" = True
python3 -c "
for i in range(5000): print('%d.%d.%d.%d' % (11+i//2000, i//200%200, i%200, 1))" > "$W/www/bad.txt"
echo 9.9.9.22 >> "$W/www/bad.txt"
t0=$(date +%s%N); ok "5 000 addresses" api POST blocklists/a/update
echo "      downloaded and loaded in $(( ($(date +%s%N)-t0)/1000000 )) ms"
ok "and they block"                         bash -c "! $L $C -o /dev/null http://9.9.9.22/"
t0=$(date +%s%N); api POST audit >/dev/null; echo "      rule check took $(( ($(date +%s%N)-t0)/1000000 )) ms"
ok "no false alarm with them"               test "$(n)" = 0

nft flush chain inet aisense_block from_wan
api POST audit >/dev/null;                  no "a change from outside is undone" in_ 9.9.9.22
nft delete table inet aisense_block
api POST audit >/dev/null;                  ok "a removed table comes back"      bash -c "! $L $C -o /dev/null http://9.9.9.22/"
ok "and it is recorded"                     test "$(n)" = 2

rm "$W/www/bad.txt" # a restart must not need the server
pkill -f "aisense serve"; sleep 0.5
dist/aisense serve -config "$W/config.json" -state "$W/state" -dnsmasq "$W/dnsmasq.conf" -netplan "$W/netplan.yaml" -networkd "$W/networkd" -pppoe "$W/peer" -resolved "$W/resolved.conf" -dns-block "$W/block.servers" -chrony "$W/chrony" -plugins "$W/plugins" -plugin-run "$W/pr" -tls "$W/tls" -leases "$W/leases" -socket "$W/run/core.sock" -web-user root >>"$W/serve.log" 2>&1 &
ok "after a restart, from the saved copy"   till listed 9.9.9.22
till api POST login -d '{"User":"admin","Password":"e2e-password"}'
put "c['blocklists']['enabled']=False" >/dev/null; api POST apply >/dev/null
ok "turned off"                             till out 9.9.9.22
api POST rollback >/dev/null
ok "undone: blocking again"                 bash -c "! $L $C -o /dev/null http://9.9.9.22/"
put "c['blocklists']={}" >/dev/null; apply
no "removed with its table"                 nft list table inet aisense_block

echo "-- watch, allow and your own entries"
mine="dict(id='a',name='x',url='http://203.0.113.9/bad.txt',kind='ip4')"
printf '9.9.9.20\n' > "$W/www/bad.txt"
put "c['blocklists']=dict(enabled=True,lists=[$mine|dict(action='watch')])" >/dev/null; apply; api POST blocklists/a/update >/dev/null
ok "watched: nothing is blocked"            out 9.9.9.20
ok "also from outside"                      in_ 9.9.9.20
ok "but counted"                            test "$(status 's["blocked_in"]>0 and s["blocked_out"]>0')" = True
ok "and marked for the log"                 sh -c "nft list table inet aisense_block | grep -q 'aisense:match:list_a:'"
printf '9.9.9.21\n' > "$W/www/ok.txt"
put "c['blocklists']=dict(enabled=True,deny=[dict(value='9.9.9.20'),dict(value='9.9.9.21')],lists=[dict(id='w',name='w',url='http://203.0.113.9/ok.txt',kind='ip4',action='allow')])" >/dev/null; apply; api POST blocklists/w/update >/dev/null
no "your own entry is blocked"              out 9.9.9.20
no "from outside too"                       in_ 9.9.9.20
ok "a list of the kind allow wins over it"  out 9.9.9.21
ok "both ways"                              in_ 9.9.9.21
$I ip addr add 2001:db8:f::9/64 dev eth0 nodad; ip addr add 2001:db8:f::2/64 dev wan0 nodad
printf '9.9.9.20\n2600:dead::/48\n' > "$W/www/bad.txt"
put "c['blocklists']=dict(enabled=True,lists=[$mine|dict(kind='ip6')])" >/dev/null; apply; api POST blocklists/a/update >/dev/null
ok "an IPv6 list takes IPv6 only"           sh -c "nft list set inet aisense_block b6_a | grep -q 2600:dead:: && ! nft list table inet aisense_block | grep -q 9.9.9.20"

echo "-- names"
cat > "$W/dns.py" <<'P'
import socket,struct,sys
def name(n): return b''.join(bytes([len(x)])+x.encode() for x in n.split('.'))+b'\0'
if sys.argv[1]=='serve': # the DNS server of the Internet: every name is 9.9.9.99
    s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.bind(('203.0.113.9',53))
    while True:
        q,a=s.recvfrom(512); n=q.index(b'\0',12)+5
        s.sendto(q[:2]+struct.pack('>5H',0x8180,1,1,0,0)+q[12:n]+b'\xc0\x0c'+struct.pack('>HHIH',1,1,0,4)+bytes([9,9,9,99]),a)
s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.settimeout(2); s.sendto(struct.pack('>6H',7,0x100,1,0,0,0)+name(sys.argv[2])+struct.pack('>2H',1,1),(sys.argv[1],53))
r=s.recv(512); print('yes' if struct.unpack('>H',r[6:8])[0] else 'no')
P
$I python3 "$W/dns.py" serve & sleep 0.3
ask() { $L python3 "$W/dns.py" "${2:-192.168.1.1}" "$1" 2>/dev/null; }
is() { test "$(ask "$2" "${3:-}")" = "$1"; }
printf '0.0.0.0 ads.example.com\n||tracker.net^\n' > "$W/www/names.txt"
ok "before: the name resolves"              till is yes ads.example.com
names="dict(id='n',name='Ads',url='http://203.0.113.9/names.txt',kind='dns',group='ads')"
put "c['blocklists']=dict(enabled=True,allow=[dict(value='good.tracker.net')],deny=[dict(value='social.org',note='mine')],lists=[$names])" >/dev/null; apply
ok "a listed name does not exist"           till is no ads.example.com
ok "nor any below it"                       is no x.y.tracker.net
ok "your own name is blocked"               is no www.social.org
ok "an allowed name below resolves"         is yes good.tracker.net
ok "other names resolve"                    is yes example.com
ok "the file is for dnsmasq to read"        test "$(stat -c %a "$W/block.servers")" = 644
ok "blocked names are logged"               grep -q '^log-queries=extra' "$W/dnsmasq.conf"
printf 'fresh.org\n' > "$W/www/names.txt"
ok "new names"                              api POST blocklists/n/update
ok "take effect"                            till is no fresh.org
ok "old ones are free"                      is yes ads.example.com
rm "$W/block.servers"; api POST audit >/dev/null; ok "a removed file comes back" test -s "$W/block.servers"
ok "another DNS server answers, for now"    is yes fresh.org 203.0.113.9
put "c['blocklists']['force_dns']=True" >/dev/null; apply
ok "forced: it is answered here"            is no fresh.org 203.0.113.9
$I python3 -c "
import socket; s=socket.create_server(('203.0.113.9',853)); k=[]
while 1: k.append(s.accept())" & sleep 0.3
dot() { $L python3 -c "import socket; socket.create_connection(('203.0.113.9',853),2)"; }
ok "DNS over TLS works"                     dot
put "c['blocklists']['block_dot']=True" >/dev/null; apply
no "until it is blocked"                    dot
echo "-- block page"
put "c['blocklists']['page']=True" >/dev/null; apply
page() { $L curl -s -m 4 -H "Accept: ${2:-text/html}" "http://10.10.10.1$1" -H 'Host: fresh.org'; }
ok "a blocked name leads to the page"       till $L python3 -c "import socket,struct,sys; s=socket.socket(2,2); s.settimeout(2); s.sendto(struct.pack('>6H',7,256,1,0,0,0)+b'\\5fresh\\3org\\0\\0\\1\\0\\1',('192.168.1.1',53)); r=s.recv(512); sys.exit(r[-4:]!=bytes([10,10,10,1]))"
ok "read from a file of the configuration"  grep -q "^conf-file=$W/block.servers" "$W/dnsmasq.conf"
ok "the page says why"                      till sh -c "$(declare -f page); L='$L'; page / | grep -q 'List: Ads'"
ok "a picture says it too"                  sh -c "$L curl -s -m 4 -H 'Host: fresh.org' http://10.10.10.1/banner.gif | grep -q '<svg'"
no "https is refused"                       $L curl -sk -m 4 https://10.10.10.1/
quick() { local a=$(date +%s%N); $L curl -sk -m 8 https://10.10.10.1/ >/dev/null; test $(( ($(date +%s%N)-a)/1000000 )) -lt 900; }
ok "at once"                                quick
no "the page is not reachable from WAN"     $I curl -s -m 3 http://203.0.113.2:8880/
put "c['blocklists']['page']=False" >/dev/null; apply
ok "without the page: no such name again"   till is no fresh.org
echo "-- one clock for all"
python3 -c 'import socket
s=socket.socket(2,2); s.bind(("192.168.1.1",123))
while True:
    d,a=s.recvfrom(100); s.sendto(b"time",a)' & CLOCK=$!
put "c['time']=dict(serve=True,redirect=True)" >/dev/null; apply
ok "asking another time server is answered here" $L python3 -c "import socket; s=socket.socket(2,2); s.settimeout(3); s.sendto(b'x'*48,('9.9.9.20',123)); d,a=s.recvfrom(100); assert d==b'time' and a[0]=='9.9.9.20'"
put "c['time']=dict()" >/dev/null; apply; kill $CLOCK
put "c['blocklists']['enabled']=False" >/dev/null; apply
ok "off: names resolve again"               till is yes fresh.org
ok "and dnsmasq is as before"               sh -c "! grep -qE 'servers-file|log-queries' $W/dnsmasq.conf && [ ! -e $W/block.servers ]"
echo "-- schedules"
$I python3 -c 'import socket,threading
s=socket.socket(); s.setsockopt(1,2,1); s.bind(("9.9.9.20",9100)); s.listen()
def echo(c):
    while d:=c.recv(100): c.send(d)
while True: threading.Thread(target=echo,args=(s.accept()[0],),daemon=True).start()' & ECHO=$!
start=$(date -d '+1 minute' +%H:%M); end=$(date -d '+20 minutes' +%H:%M)
put "c['schedules']=[dict(id='s1',name='soon',days=[0,1,2,3,4,5,6],**{'from':'$start','to':'$end'})]; c['rules'].insert(0,dict(id='b9',enabled=True,interface='lan',action='block',proto='tcp',src='any',src_port='',dst='9.9.9.20',dst_port='9100',log=False,description='bedtime',schedule='s1'))" >/dev/null; apply
sleep 1; rm -f "$W/open"
$L python3 -c 'import socket,time,sys
c=socket.create_connection(("9.9.9.20",9100),3); c.settimeout(3)
try:
    while True:
        c.send(b"x"); assert c.recv(1); open(sys.argv[1],"w").write("1"); time.sleep(1)
except Exception: open(sys.argv[1],"w").write("cut")' "$W/open" & TALK=$!
sleep 3; ok "before its time the rule does not count" grep -q 1 "$W/open"
ok "at its time the open connection ends" bash -c "for i in \$(seq 100); do grep -q cut '$W/open' && exit 0; sleep 1; done; exit 1"
no "and no new one is let through" $L timeout 4 python3 -c 'import socket; socket.create_connection(("9.9.9.20",9100),2)'
put "c['rules'].pop(0); c.pop('schedules')" >/dev/null; apply; kill $ECHO $TALK 2>/dev/null
echo "-- a new block rule and what is open already"
$I python3 -c 'import socket,threading
s=socket.socket(); s.setsockopt(1,2,1); s.bind(("9.9.9.20",9101)); s.listen()
def echo(c):
    while d:=c.recv(100): c.send(d)
while True: threading.Thread(target=echo,args=(s.accept()[0],),daemon=True).start()' & ECHO=$!
sleep 1; rm -f "$W/open"
$L python3 -c 'import socket,time,sys
c=socket.create_connection(("9.9.9.20",9101),3); c.settimeout(2); n=0
try:
    while True:
        c.send(b"x"); assert c.recv(1); n+=1; open(sys.argv[1],"w").write(str(n)); time.sleep(0.3)
except Exception: open(sys.argv[1],"w").write("cut")' "$W/open" & TALK=$!
block() { put "c['rules']=[r for r in c['rules'] if r['id']!='b8']; c['rules'].insert(0,dict(id='b8',enabled=True,interface='lan',action='block',proto='tcp',src='any',src_port='',dst='9.9.9.20',dst_port='$1',log=False,description='stop',cut=$2))" >/dev/null; apply; }
alive() { local a=$(cat "$W/open"); sleep 2; test "$(cat "$W/open")" != cut -a "$(cat "$W/open")" != "$a"; }
sleep 1; block 9101 False
ok "an ordinary block leaves it open"       alive
block 9999 True
ok "cutting another port leaves it open"    alive
block 9101 True
ok "cutting this one ends it"               bash -c "for i in \$(seq 30); do grep -q cut '$W/open' && exit 0; sleep 0.5; done; exit 1"
put "c['rules']=[r for r in c['rules'] if r['id']!='b8']" >/dev/null; apply; kill $ECHO $TALK 2>/dev/null
echo "-- speed limit per machine"
head -c 8000000 /dev/zero > "$W/www/big"
took() { local a=$(date +%s%N); $L curl -sf -m 60 -o /dev/null http://203.0.113.9/big || return 1; echo $(( ($(date +%s%N)-a)/1000000 )); }
ok "without a limit it is quick"            test "$(took)" -lt 1500
put "c['limits']=[dict(id='l1',target='lan:net',down=8)]" >/dev/null; apply
ms=$(took); ok "8 Mbit/s: 8 MB take about 7 s ($ms ms)" test "$ms" -gt 5500 -a "$ms" -lt 12000
put "c['limits']=[dict(id='l1',target='lan:net',down=8,shared=True)]" >/dev/null; apply
ms=$(took); ok "shared limit too ($ms ms)"  test "$ms" -gt 5500 -a "$ms" -lt 12000
put "c['limits']=[dict(id='l1',target='192.168.1.200',down=1)]" >/dev/null; apply
ok "another machine is not limited"         test "$(took)" -lt 1500
put "c.pop('limits')" >/dev/null; apply

[ $fails = 0 ] || { echo "$fails failed"; tail -30 "$W/serve.log"; exit 1; }
echo "All block list checks passed"
