"""Sends one DHCPDISCOVER and exits 0 if an address in [lo, hi] is offered."""
import ipaddress, os, socket, struct, sys
dev, lo, hi = sys.argv[1], *map(ipaddress.ip_address, sys.argv[2:4])
mac = bytes.fromhex(open(f"/sys/class/net/{dev}/address").read().strip().replace(":", "")) if os.path.exists(f"/sys/class/net/{dev}/address") else b"\x02\0\0\0\0\x77"
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
s.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
s.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, dev.encode())
s.bind(("", 68)); s.settimeout(10)
xid = os.urandom(4)
s.sendto(struct.pack("!4B4sHH16x16s64x128x4s", 1, 1, 6, 0, xid, 0, 0x8000, mac, b"\x63\x82\x53\x63") + b"\x35\x01\x01\xff", ("255.255.255.255", 67))
while True:
    d = s.recv(2048)
    if d[4:8] == xid:
        ip = ipaddress.ip_address(d[16:20]); print(ip)
        sys.exit(0 if lo <= ip <= hi else 1)
