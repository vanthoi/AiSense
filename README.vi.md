# AiSense

[English](README.md) | Tiếng Việt

**[Trang giới thiệu](https://vanthoi.github.io/AiSense/?lang=vi)** · [Tải về](https://github.com/vanthoi/AiSense/releases) · [Báo lỗi](https://github.com/vanthoi/AiSense/issues/new) · [Discord](https://discord.gg/gE9pJ86jUd) · [Reddit](https://www.reddit.com/r/AiSenseFirewall/)

▶ [Xem video giới thiệu](https://youtu.be/SmKYiCilrH4)

Tường lửa và router cho Ubuntu, quản lý qua web, có trợ lý AI. Lấy cảm hứng từ cách làm việc của pfSense nhưng viết mới hoàn toàn bằng Go trên nftables: không chứa mã pfSense và không liên quan tới Netgate.

## Tính năng chính

- Tường lửa, NAT, alias, lịch, chặn theo danh sách, chống tấn công, giới hạn băng thông
- Nhiều WAN, PPPoE, VLAN, bridge, LAGG, IPv6, Wi-Fi
- DHCP, DNS, dynamic DNS, captive portal, máy chủ PPPoE
- VPN: WireGuard, OpenVPN, IPsec
- Dự phòng hai tường lửa, sao lưu tự động, cập nhật có tự quay lại khi lỗi
- SNMP, UPnP, IPTV (IGMP proxy), Wake-on-LAN, UPS, lệnh hẹn giờ, giám sát dịch vụ
- Lưu lượng theo thiết bị, nhật ký hệ thống, bắt gói tin, thông báo qua email, Telegram hoặc webhook
- Phân quyền người dùng, đăng nhập bằng RADIUS và LDAP; nhập cấu hình từ pfSense
- Plugin (Suricata, ntopng, Tailscale, OSPF & BGP, mDNS), và trợ lý AI đề xuất cấu hình (bạn duyệt rồi mới áp dụng)

## Tài liệu

| Nội dung | Tệp |
|---|---|
| Toàn bộ tính năng | [docs/FEATURES.vi.md](docs/FEATURES.vi.md) |
| Chuyển từ pfSense: nhập được gì, không nhập gì | [docs/PFSENSE.vi.md](docs/PFSENSE.vi.md) |
| Dự phòng hai máy (HA) | [docs/HA.vi.md](docs/HA.vi.md) |
| Cập nhật, nhật ký, mật khẩu và key | [docs/OPERATIONS.vi.md](docs/OPERATIONS.vi.md) |
| Viết plugin | [docs/PLUGIN.vi.md](docs/PLUGIN.vi.md) |
| Đã kiểm thử những gì | [docs/TESTING.vi.md](docs/TESTING.vi.md) |
| Thay đổi theo phiên bản | [docs/CHANGELOG.vi.md](docs/CHANGELOG.vi.md) |

## Cài đặt

Yêu cầu: Ubuntu Server 26.04 trở lên, máy 64-bit Intel/AMD (x86-64, đời cũ cũng được) hoặc ARM 64-bit (ARM64, mới thêm, chưa thử trên máy thật); một gói chung cho cả hai. Không hỗ trợ máy 32-bit, dùng netplan, **tối thiểu 2 card mạng**. Nên cài trên máy dành riêng.

**Gói Ubuntu cần có:** `nftables`, `dnsmasq`, `chrony` (cùng vài thư viện đi theo). Ubuntu Server mới cài, nhất là bản *minimized*, **thiếu** các gói này. Gói phát hành **mang sẵn** chúng cho cả Intel/AMD và ARM64 trong thư mục `packages/`, nên cài được cả khi máy chưa có Internet. Dịch vụ bật thêm sau này (OpenVPN, IPsec, Wi-Fi…) tải gói của nó lúc bật, cần Internet.

> **Khuyến nghị:** cài từ `ubuntu-26.04.1-live-server-amd64.iso` hoặc mới hơn, và ở màn hình chọn kiểu cài đặt hãy chọn **Ubuntu Server (minimized)**. Máy nhẹ hơn, ít phần mềm phải cập nhật và chạy ổn định.

Tải bản mới nhất ở trang [Releases](https://github.com/vanthoi/AiSense/releases): hai file `.tar.gz` và `.tar.gz.sha256`. Đổi `X.Y.Z` dưới đây thành số phiên bản bạn tải.

```bash
sha256sum -c aisense-X.Y.Z-linux-amd64.tar.gz.sha256   # phải báo OK
tar xzf aisense-X.Y.Z-linux-amd64.tar.gz && cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh --lang vi   # hỏi chọn auto hoặc gán thủ công
sudo reboot
```

Không cần hỏi: `sudo ./install.sh --auto --yes`, hoặc chỉ định `--wan ens33 --lan 00:0c:29:aa:bb:cc`. Xem trước mà không ghi gì: `./aisense setup --auto --yes --dry-run`.

Card được đặt tên cố định `wan0`, `lan0`, `opt1`... theo MAC bằng file `/etc/systemd/network/10-aisense-*.link`, nên đổi khe cắm không làm lẫn WAN và LAN. File netplan cũ được chuyển vào `/var/lib/aisense/netplan-backup`. Thay card hoặc đổi vai trò: chạy lại `sudo aisense setup` rồi `sudo update-initramfs -u && sudo reboot`.

**Card quản trị (nên có, cần từ 3 card):** card `mgmt0` luôn mở SSH và trang web, không làm default route. Auto chọn card đang có phiên SSH nếu còn card khác ra được Internet; hoặc chỉ định `--mgmt ens34`. Vì không nhận default route, chỉ truy cập được từ máy cùng mạng với card này.

Mở `https://<IP LAN>:8443`, tài khoản `admin`. Chứng chỉ tự ký nên trình duyệt sẽ cảnh báo. Quên mật khẩu: `sudo aisense passwd`. Gỡ: `sudo ./uninstall.sh`; lệnh hỏi có xóa luôn cấu hình và tài khoản không (`--purge` xóa, `--keep` giữ).

## Plugin

Trang **Hệ thống, Plugins** hiện danh sách từ [AiSense-Plugins](https://github.com/vanthoi/AiSense-Plugins). Trước khi cài, AiSense cho xem quyền plugin xin, gói cần cài và kho phần mềm (nếu có). Plugin riêng: dán địa chỉ GitHub hoặc tải file lên. Cách viết: [PLUGIN.vi.md](docs/PLUGIN.vi.md).

## Trợ lý AI

Nhập API key của Claude, OpenAI hoặc Google bằng nút **Provider** ở trang Trợ lý AI. Với Claude, mặc định dùng `claude-opus-5-6` (yêu cầu lưu dữ liệu 30 ngày phía Anthropic); đổi bằng `AISENSE_MODEL` trong `/etc/aisense/aisense.env`. Khi bạn hỏi, câu hỏi, cấu hình (không gồm mật khẩu), trạng thái và log liên quan, trong đó có địa chỉ IP, được gửi tới nhà cung cấp bạn chọn. Không có key thì các phần khác vẫn chạy bình thường.

## Ngôn ngữ

Mặc định là tiếng Anh. Đổi trên trang web ở ô chọn ngôn ngữ (mỗi trình duyệt tự nhớ). Dòng lệnh: `./install.sh --lang vi`, hoặc đặt biến ngay sau `sudo`: `sudo AISENSE_LANG=vi aisense nics`. Nhật ký trong máy luôn ghi tiếng Anh, trang web dịch khi hiển thị.



## Yên tâm khi dùng

Bản cài đặt có kèm mã kiểm tra SHA-256 và chữ ký. API key của AI là của bạn, lưu mã hóa trên máy bạn; câu hỏi được gửi thẳng tới nhà cung cấp bạn chọn.

## Thống kê ẩn danh

Từ bản 0.22.2, mỗi ngày AiSense báo cho tác giả một lần, **để biết có bao nhiêu máy đang dùng và ở quốc gia nào, từ đó tập trung phát triển đúng chỗ**. Chỉ gửi một mã ngẫu nhiên và số phiên bản. Máy chủ ghi quốc gia và không lưu địa chỉ IP; không gửi gì về mạng, cấu hình hay lưu lượng của bạn. Mặc định bật. Tắt ở **Hệ thống, Cài đặt chung: mục Thống kê ẩn danh** (trong 15 phút đầu chưa gửi gì).

## Kiểm thử

Đã thử gì, kết quả và phần chưa thử: [docs/TESTING.vi.md](docs/TESTING.vi.md).

## Giấy phép

AiSense được sử dụng miễn phí, bạn được quyền dùng cho mục đích cá nhân hay cho công ty. Nhưng bạn không được quyền mua bán. Xem [LICENSE.vi.md](LICENSE.vi.md).
