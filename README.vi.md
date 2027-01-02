# AiSense

[English](README.md) | Tiếng Việt

**[Trang giới thiệu](https://vanthoi.github.io/AiSense/?lang=vi)** · [Tải về](https://github.com/vanthoi/AiSense/releases) · [Báo lỗi](https://github.com/vanthoi/AiSense/issues/new) · [Discord](https://discord.gg/gE9pJ86jUd)

▶ [Xem video giới thiệu](https://youtu.be/SmKYiCilrH4)

**Tự bảo vệ nhà và công ty trước thời đại AI.** Máy tính, camera, thiết bị IoT và dữ liệu cá nhân luôn nằm trong tầm ngắm của tin tặc khi không có tường lửa đủ mạnh. **AiSense** giúp bạn bảo vệ chúng, như một người gác cổng ngày đêm. Tự dựng tường lửa và router trên Ubuntu, quản lý qua web, có trợ lý AI. Lấy cảm hứng từ cách làm việc của pfSense nhưng viết mới hoàn toàn bằng Go trên nftables: không chứa mã pfSense và không liên quan tới Netgate.

## Modem nhà mạng đã đủ chưa?

Modem nhà mạng được làm ra để đưa Internet vào nhà: thường ít được cập nhật và chỉ có tường lửa căn bản. Đặt AiSense phía sau (tốt nhất chuyển modem sang chế độ bridge) để có chống dò quét, chặn trang độc hại, mã hóa DNS, tách mạng cho camera và IoT, và biết máy nào đang làm gì.

## Có gì

- **Tường lửa:** quy tắc, NAT, alias, lịch, chặn quảng cáo, trang độc hại và quốc gia, giới hạn thiết bị chỉ ra nơi cho phép, chống tấn công, giới hạn băng thông
- **Mạng:** nhiều WAN, PPPoE, VLAN, IPv6, Wi-Fi, DHCP, DNS
- **VPN:** WireGuard, OpenVPN, IPsec
- **Giám sát:** sơ đồ thiết bị, mỗi máy dùng web và ứng dụng nào (mặc định tắt), chặn theo giờ, cảnh báo máy bất thường
- **Vận hành:** hai máy dự phòng, sao lưu tự động, cập nhật lỗi tự quay lại, nhập cấu hình từ pfSense
- **Mở rộng:** plugin (Suricata phát hiện và ngăn chặn xâm nhập IDS/IPS, ntopng, Tailscale...), trợ lý AI đề xuất cấu hình, bạn duyệt mới áp dụng

Đầy đủ: [danh sách tính năng](docs/FEATURES.vi.md).

Bạn chỉ nói muốn gì; quy tắc, NAT và phần đi kèm do chương trình tự sinh theo quy tắc cố định (không phải AI), và hiện đủ để bạn kiểm tra: [AiSense làm sẵn phần khó](docs/features/automatic.vi.md).

## Cài đặt

Ba bước: **(1)** cài Ubuntu Server lên máy (khởi động từ USB, trả lời các câu hỏi; ổ đĩa bị xóa hết), **(2)** chép dán vài lệnh dưới đây để cài AiSense và chọn cổng nào cắm Internet, cổng nào cắm mạng trong nhà, **(3)** sau khi khởi động lại, mọi việc làm trên trang web.

Cần **Ubuntu Server 26.04 trở lên** (nên chọn *minimized*), máy 64-bit (x86-64 hoặc ARM64, ARM64 chưa thử trên máy thật), **ít nhất 2 card mạng**, máy dành riêng. Gói cài mang sẵn phần mềm cần thiết nên cài được khi chưa có Internet.

Tải hai file `.tar.gz` và `.tar.gz.sha256` ở [Releases](https://github.com/vanthoi/AiSense/releases). Ở dòng đầu, ghi số phiên bản bạn đã tải:

```bash
V=0.22.7   # số phiên bản cần cài
sha256sum -c aisense-$V-linux-amd64.tar.gz.sha256   # phải báo OK
tar xzf aisense-$V-linux-amd64.tar.gz && cd aisense-$V-linux-amd64
sudo ./install.sh --lang vi   # hỏi chọn auto hoặc gán thủ công
sudo reboot
```

Mở `https://<IP LAN>:8443`, tài khoản `admin`. Trình duyệt sẽ cảnh báo vì chứng chỉ tự ký. Quên mật khẩu: `sudo aisense passwd`. Gỡ: `sudo ./uninstall.sh` (gỡ sạch hoặc giữ cấu hình, xem [hướng dẫn](docs/OPERATIONS.vi.md#gỡ-aisense)).

## Riêng tư

- **Giám sát web và ứng dụng** mặc định tắt. Thấy tên miền và IP, không thấy nội dung. Hãy báo cho người dùng mạng và làm đúng luật nơi bạn ở.
- **Trợ lý AI** chỉ gửi khi bạn bấm Gửi, đã bỏ mật khẩu và key; nó không tự đổi gì.
- **Thống kê ẩn danh** (mặc định bật): mỗi ngày gửi một mã ngẫu nhiên và số phiên bản để đếm số máy. Tắt ở Hệ thống, Cài đặt chung.

## Mã nguồn và bảo mật

Toàn bộ mã nguồn ở đây: `make build` để biên dịch bằng Go. Mã được viết với sự trợ giúp của AI và **chưa được bên độc lập nào kiểm định**. Phát hiện lỗ hổng bảo mật? Xin báo kín, xem [SECURITY.md](SECURITY.md). Plugin là chương trình của người viết ra nó và chạy trên tường lửa của bạn: chỉ cài cái bạn tin.

## Tài liệu

[Tính năng](docs/FEATURES.vi.md) · [Chuyển từ pfSense](docs/PFSENSE.vi.md) · [Vận hành](docs/OPERATIONS.vi.md) · [Hai máy dự phòng](docs/HA.vi.md) · [Đồng bộ giữa các nơi](docs/SITESYNC.vi.md) · [Viết plugin](docs/PLUGIN.vi.md) · [Đã kiểm thử gì](docs/TESTING.vi.md) · [Thay đổi](docs/CHANGELOG.vi.md)

## Ủng hộ AiSense

Nếu AiSense giúp mạng của bạn an toàn và chạy êm, hãy mời tác giả một ly cà phê. Mỗi đóng góp, dù nhỏ, giúp dự án được chăm sóc và phát triển tiếp. Cảm ơn bạn!

- USDT, mạng **BNB Smart Chain (BEP20)**: `0x2e9795d38ef3fdd8ad6debad3fddb0d2a61e6503`
- Chỉ gửi USDT qua mạng này; gửi loại khác hoặc qua mạng khác sẽ mất tiền.
- Chuyển khoản tại Việt Nam, quét mã VietQR:

<img src="docs/img/donate-vietqr.png" width="280" alt="VietQR">

## Giấy phép

AiSense được sử dụng miễn phí, bạn được quyền dùng cho mục đích cá nhân hay cho công ty. Nhưng bạn không được quyền mua bán. Xem [LICENSE.vi.md](LICENSE.vi.md).
