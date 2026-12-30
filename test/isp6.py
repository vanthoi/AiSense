"""A small DHCPv6 server for tests: isp6.py <interface> <address to give> [<prefix/size to delegate>].
Answers direct requests and those that come through a relay (RFC 8415)."""
import ipaddress, socket, struct, sys
addr, pd = None, None
opt = lambda t, b: struct.pack("!HH", t, len(b)) + b
def opts(b):
    while len(b) >= 4:
        t, n = struct.unpack("!HH", b[:4]); yield t, b[4:4 + n]; b = b[4 + n:]
def answer(m):
    if m[0] == 12:  # relay-forward: the same frame goes back around the answer
        out = b""
        for t, v in opts(m[34:]):
            if t == 9: inner = answer(v); out += opt(9, inner) if inner else b""
            if t == 18: out += opt(18, v); print("from interface", v.decode(), flush=True)
            if t == 79: print("from machine", v[2:].hex(":"), flush=True)
        print("relayed for link", ipaddress.IPv6Address(m[2:18]), flush=True)
        return b"\x0d" + m[1:34] + out
    kind = {1: 2, 3: 7, 5: 7, 6: 7, 8: 7, 11: 7}.get(m[0])
    if not kind: return None
    out = opt(2, b"\0\3\0\1\2\0\0\0\0\x99")
    for t, v in opts(m[4:]):
        if t == 1: out += opt(1, v)
        if t == 3: out += opt(3, v[:4] + struct.pack("!II", 300, 480) + opt(5, addr + struct.pack("!II", 600, 900)))
        if t == 25:
            hint = [x[8] for o, x in opts(v[12:]) if o == 26]
            print("asks for a prefix", hint, flush=True)
            if pd: out += opt(25, v[:4] + struct.pack("!II", 300, 480) + opt(26, struct.pack("!IIB", 600, 900, pd.prefixlen) + pd.network_address.packed))
            else: out += opt(25, v[:4] + bytes(8) + opt(13, b"\0\6none"))
    return bytes([kind]) + m[1:4] + out
def main():
    global addr, pd
    dev, addr = sys.argv[1], ipaddress.IPv6Address(sys.argv[2]).packed
    pd = ipaddress.IPv6Network(sys.argv[3]) if len(sys.argv) > 3 else None
    s = socket.socket(socket.AF_INET6, socket.SOCK_DGRAM); s.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, dev.encode()); s.bind(("::", 547))
    s.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_JOIN_GROUP, socket.inet_pton(socket.AF_INET6, "ff02::1:2") + struct.pack("@I", socket.if_nametoindex(dev)))
    while True:
        m, who = s.recvfrom(4000)
        a = answer(m)
        print("message", m[0], "from", who[0], "answered" if a else "ignored", flush=True)
        if a: s.sendto(a, who)
if __name__ == "__main__": main()
