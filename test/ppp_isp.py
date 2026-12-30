"""A pretend provider: PPPoE with IPv4, IPv6 and a delegated prefix, all in user
space. ppp_isp.py <interface> [<prefix/size>|noipv6] [<number of its network>].
Every address answers ping; after SIGUSR1 only the provider itself does."""
import ipaddress, signal, socket, struct, sys
import isp6
dev, what = sys.argv[1], (sys.argv + ["2001:db8:4400::/60"])[2]
six = what != "noipv6"; net = "198.18.%s." % (sys.argv[3] if len(sys.argv) > 3 else 9); cut = []
signal.signal(signal.SIGUSR1, lambda *_: cut.clear() if cut else cut.append(1))
isp6.addr, isp6.pd = ipaddress.IPv6Address("2001:db8:f::77").packed, ipaddress.IPv6Network(what) if six else None
s = socket.socket(socket.AF_PACKET, socket.SOCK_RAW, socket.htons(3)); s.bind((dev, 0)); me = s.getsockname()[4]
LL = ipaddress.IPv6Address("fe80::99").packed; SID = 0x1234; peer = None; said = set()
def say(*a):
    if a not in said: said.add(a); print(*a, flush=True)
def disc(dst, code, sid, tags): s.send(dst + me + b"\x88\x63\x11" + struct.pack("!BHH", code, sid, len(tags)) + tags)
def ppp(proto, p): s.send(peer + me + b"\x88\x64\x11\0" + struct.pack("!HHH", SID, len(p) + 2, proto) + p)
def ctl(proto, code, i, d=b""): ppp(proto, struct.pack("!BBH", code, i, len(d) + 4) + d)
def csum(b):
    b += b"\0" * (len(b) % 2); c = sum(struct.unpack(f"!{len(b)//2}H", b)); c = (c >> 16) + (c & 65535); return ~(c + (c >> 16)) & 65535
def ip6(src, dst, nh, p, at):
    c = csum(src + dst + struct.pack("!II", len(p), nh) + p) or 65535
    ppp(0x57, struct.pack("!IHBB", 6 << 28, len(p), nh, 255) + src + dst + p[:at] + struct.pack("!H", c) + p[at + 2:])
while True:
    f = s.recv(2000)
    if f[6:12] == me: continue
    if f[12:14] == b"\x88\x63":
        n = struct.unpack("!H", f[18:20])[0]; tags = f[20:20 + n]
        if f[15] == 9: disc(f[6:12], 7, 0, tags + b"\x01\x02\0\x03ISP")
        if f[15] == 0x19: peer = f[6:12]; disc(peer, 0x65, SID, tags); say("session")
        continue
    if f[12:14] != b"\x88\x64" or f[6:12] != peer or struct.unpack("!H", f[16:18])[0] != SID: continue
    n, proto = struct.unpack("!HH", f[18:22]); p = f[22:20 + n]
    if proto == 0xC021:
        if p[0] == 1: ctl(proto, 2, p[1], p[4:]); ctl(proto, 1, 1, b"\5\6abcd")  # any earlier and the kernel is not listening yet
        if p[0] == 9: ctl(proto, 10, p[1], b"abcd" + p[8:])
        if p[0] == 8: say("client rejects", p[4:6].hex())
    elif proto == 0x8021 and p[0] == 1:
        want = socket.inet_aton(net + "2")
        if p[6:10] == want: ctl(proto, 2, p[1], p[4:]); ctl(proto, 1, 1, b"\3\6" + socket.inet_aton(net + "1"))
        else: ctl(proto, 3, p[1], b"\3\6" + want)
    elif proto == 0x8057:
        if not six: ctl(0xC021, 8, 7, struct.pack("!H", proto) + p)
        elif p[0] == 1: ctl(proto, 2, p[1], p[4:]); ctl(proto, 1, 1, b"\1\x0a" + LL[8:])
    elif proto == 0x21 and p[9] == 1 and p[20] == 8:
        say("ping to", socket.inet_ntoa(p[16:20]))
        if cut and p[16:18] != b"\xc6\x12": continue
        r = b"\0\0\0\0" + p[24:]; r = r[:2] + struct.pack("!H", csum(r)) + r[4:]
        h = p[:12] + p[16:20] + p[12:16]; ppp(0x21, h + r)
    elif proto == 0x57:
        src, dst, q = p[8:24], p[24:40], p[40:]
        if p[6] == 58 and q[0] == 133: ip6(LL, src, 58, b"\x86\0\0\0\x40\xc0\x07\x08" + bytes(8), 2); say("announced")
        if cut and p[6] == 58 and q[0] == 128: continue
        if p[6] == 58 and q[0] == 128: ip6(dst, src, 58, b"\x81\0\0\0" + q[4:], 2); say("ping from", ipaddress.IPv6Address(src))
        if p[6] == 17 and q[2:4] == b"\x02\x23":
            a = isp6.answer(q[8:])
            if a: ip6(LL, src, 17, struct.pack("!HHHH", 547, 546, len(a) + 8, 0) + a, 6)
