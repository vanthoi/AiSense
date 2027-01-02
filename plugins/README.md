# AiSense-Plugins

Plugins for [AiSense](https://github.com/vanthoi/AiSense), the Ubuntu firewall. AiSense reads `plugins.json` here and offers them on **System, Plugins**.

Kho plugin của AiSense. AiSense đọc file `plugins.json` ở đây và hiện danh sách tại **Hệ thống, Plugins**.

| Plugin | Menu | What it does / Chức năng |
|---|---|---|
| ntopng | Diagnostics / Chẩn đoán | Traffic analysis with [ntopng](https://www.ntop.org/) / Phân tích lưu lượng |
| Tailscale | VPN | Reach your network from anywhere; needs AiSense 0.22.1 and a Tailscale account / Vào mạng nội bộ từ xa; cần AiSense 0.22.1 và tài khoản Tailscale |
| Suricata | Services / Dịch vụ | Intrusion detection, optional IPS and blocking; needs AiSense 0.22.7 and 1 GB RAM / Phát hiện xâm nhập, IPS và chặn tùy chọn; cần AiSense 0.22.7 và 1 GB RAM |
| OSPF & BGP | Services / Dịch vụ | Exchange routes with other routers (FRR); needs AiSense 0.22.1 / Trao đổi đường đi với router khác (FRR); cần AiSense 0.22.1 |
| Children / Trẻ em | Services / Dịch vụ | Filter the web on your children's devices; needs AiSense 0.22.7 / Lọc web trên thiết bị của con; cần AiSense 0.22.7 |
| mDNS reflector | Services / Dịch vụ | Find printers, TVs, speakers across VLANs / Thấy máy in, TV, loa qua các VLAN |

A plugin is a program of its author running on your firewall: install only those you trust.

Plugin là chương trình của người viết ra nó, chạy trên tường lửa của bạn: chỉ cài cái bạn tin.

## Install / Cài đặt

1. **System, Plugins**, then **Install** next to the plugin / bấm **Cài plugin**.
2. Read what it asks for, then accept / đọc các quyền plugin xin rồi đồng ý.

Needs AiSense 0.22.0 or newer. AiSense checks every package against the SHA-256 in the list. A plugin runs isolated, with only the permissions you accepted. ntopng also adds ntop's package source (packages.ntop.org), removed with the plugin.

## ntopng

- Page: port 3001, HTTPS. First sign-in `admin` / `admin`: **change it at once** / đổi mật khẩu ngay.
- From a card other than LAN, allow TCP 3001 to the firewall in its rules / từ card khác LAN, thêm rule cho phép TCP 3001.
- ntopng is ntop's software under its own license; this plugin only installs and runs it.

## Your own plugin / Plugin của bạn

See [PLUGIN.md](https://github.com/vanthoi/AiSense/blob/main/docs/PLUGIN.md) ([tiếng Việt](https://github.com/vanthoi/AiSense/blob/main/docs/PLUGIN.vi.md)). It does not have to be listed here: paste its address on the Plugins page.
