"""Asks for IPv6 settings like a new machine and prints what is offered:
dhcp6_probe.py <interface> [seconds]. Changes nothing on this machine."""
import socket, struct, sys, time
dev, wait = sys.argv[1], float(sys.argv[2]) if len(sys.argv) > 2 else 5
mac = __import__("fcntl").ioctl(socket.socket(), 0x8927, struct.pack("256s", dev.encode()))[18:24]
ll = bytes.fromhex("fe80000000000000") + bytes([mac[0] ^ 2]) + mac[1:3] + b"\xff\xfe" + mac[3:]
s = socket.socket(socket.AF_PACKET, socket.SOCK_RAW, socket.htons(0x86DD)); s.bind((dev, 0)); s.settimeout(.3)
s.setsockopt(263, 1, struct.pack("iHH8s", socket.if_nametoindex(dev), 2, 0, b""))
ip = lambda b: socket.inet_ntop(socket.AF_INET6, b)
opt = lambda t, b: struct.pack("!HH", t, len(b)) + b
def send(dst, proto, p, at, hops):
    dst = socket.inet_pton(socket.AF_INET6, dst); d = ll + dst + struct.pack("!II", len(p), proto) + p; d += b"\0" * (len(d) % 2)
    c = sum(struct.unpack(f"!{len(d)//2}H", d)); c = (c >> 16) + (c & 65535); c = ~(c + (c >> 16)) & 65535
    s.send(b"\x33\x33" + dst[12:] + mac + b"\x86\xdd" + struct.pack("!IHBB", 6 << 28, len(p), proto, hops) + ll + dst + p[:at] + struct.pack("!H", c or 65535) + p[at + 2:])
ask = b"\x01abc" + opt(1, b"\0\3\0\1" + mac) + opt(3, b"\0\0\0\1" + b"\0" * 8) + opt(6, b"\0\x17") + opt(8, b"\0\0")
end, again, seen = time.time() + wait, 0, set()
while time.time() < end:
    if time.time() > again:
        send("ff02::2", 58, b"\x85\0\0\0\0\0\0\0\1\1" + mac, 2, 255)
        send("ff02::1:2", 17, struct.pack("!HHHH", 546, 547, 8 + len(ask), 0) + ask, 6, 1); again = time.time() + 1.5
    try: f = s.recv(2000)
    except TimeoutError: continue
    p, out = f[54:], None
    if f[20] == 58 and p[0] == 134:
        out, o = f"RA managed={p[5] >> 7} other={p[5] >> 6 & 1} router={int(p[6:8] != bytes(2))}", p[16:]
        while len(o) > 7 and o[1]:
            if o[0] == 3: out += f" prefix={ip(o[16:32])}/{o[2]} auto={o[3] >> 6 & 1} preferred={int(o[8:12] != bytes(4))}"
            if o[0] == 25: out += " dns=" + ",".join(ip(o[k:k + 16]) for k in range(8, o[1] * 8, 16))
            o = o[o[1] * 8:]
        out += f" priority={['normal', 'high', '?', 'low'][p[5] >> 3 & 3]} lifetime={int.from_bytes(p[6:8])}"
    elif f[20] == 17 and p[2:4] == b"\x02\x22":
        out, o = "DHCPv6", p[12:]
        while len(o) >= 4:
            t, n = struct.unpack("!HH", o[:4]); v, o = o[4:4 + n], o[4 + n:]
            if t == 3 and len(v) >= 32 and v[12:14] == b"\0\5": out += " address=" + ip(v[16:32])
            if t == 23: out += " dns=" + ip(v[:16])
    if out and out not in seen: seen.add(out); print(out, flush=True)
