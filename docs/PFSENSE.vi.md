# Chuyển từ pfSense sang

[README](../README.vi.md)

Ở trang Sao lưu & khôi phục, chọn tệp sao lưu pfSense (`config.xml`). Bạn chọn mỗi interface vào card nào, xem trước kết quả rồi nạp vào bản nháp. Mạng không đổi gì cho đến khi bấm Áp dụng. Những gì bảng dưới ghi là không nhập thì **không phải lỗi, không cần báo**.

| pfSense | Nhập được | Phần bỏ lại hoặc khác |
|---|---|---|
| Interface: IP tĩnh, DHCP, PPPoE, IPv6 | Có | Kiểu IPv6 mà AiSense không có |
| VLAN, bridge, LAGG, GRE, GIF | Có | Quy tắc trên từng cổng của bridge |
| Alias | Một phần | Alias tự tải danh sách: dùng mục Chặn theo danh sách |
| Quy tắc, floating quy tắc | Một phần (gồm giới hạn số kết nối và chọn gateway theo quy tắc) | "Tất cả trừ", lọc theo cổng nguồn hoặc từng loại ICMP, floating quy tắc không có "quick" |
| Lịch | Một phần | Lịch theo ngày tháng, hoặc mỗi ngày một giờ khác nhau |
| Port forward | Một phần | "Không chuyển tiếp", cổng nguồn, vài kiểu dải cổng. Mục đáng ngờ được nhập ở trạng thái tắt |
| Outbound NAT, NAT 1:1 | Một phần | NAT 1:1 chỉ cho một đích |
| Virtual IP, nhóm gateway, route tĩnh | Một phần | Loại virtual IP mà AiSense không có |
| DHCP và địa chỉ giữ riêng | Một phần (gồm chặn theo MAC, chỉ cấp cho máy đã cố định IP) | DNS, gateway riêng hoặc dải thứ hai của từng mạng; mục giữ riêng không có địa chỉ cố định |
| DNS | Một phần | Máy chủ DNS, resolver và DNSSEC, ghi đè tên máy và tên miền. Không lấy tùy chọn tự viết, bí danh tên máy, danh sách truy cập |
| Dynamic DNS | Một phần | Nhà cung cấp mà AiSense không có |
| Wake-on-LAN, UPnP, IGMP proxy | Có | |
| SNMP | Có | Nhập thành phiên bản 2c. Community "public" thì để tắt. Không có trap |
| Giới hạn băng thông | Một phần | Chỉ tốc độ mỗi đường và các giới hạn; không có hàng đợi, mức ưu tiên |
| Captive portal | Một phần | Một portal. Không lấy trang đăng nhập của pfSense và phiếu đã phát |
| Máy chủ PPPoE | Một phần | Một máy chủ, không kèm tài khoản |
| IPsec | Một phần | Nối hai nơi bằng khóa chia sẻ trước, và điện thoại đăng nhập bằng tên, mật khẩu (cần cài chứng chỉ AiSense một lần). Không nhập đường dùng chứng chỉ |
| OpenVPN | Một phần | Một máy chủ cấp chứng chỉ cho từng thiết bị; kết nối đi ra bằng chứng chỉ. Không nhập máy chủ chỉ dùng mật khẩu hoặc khóa chung |
| WireGuard | Một phần | Một giao diện |
| Tên máy, múi giờ, máy chủ giờ | Có | |
| **Người dùng và mật khẩu** | **Không** | Không bao giờ: tự tạo ở mục Người dùng. Đây là dữ liệu nhạy cảm, và cách pfSense lưu có thể thay đổi |
| Mật khẩu quản trị, cài đặt web và SSH, interface quản trị | **Không** | Máy này giữ cài đặt của nó |
| Gói pfBlockerNG, Suricata, Snort | **Không** | Thiết lập bằng tay: Chặn theo danh sách (cả quốc gia) và plugin Suricata (IDS và IPS) |
| Gói cài thêm khác, chứng chỉ không VPN nào dùng | **Không** | Thiết lập bằng tay; một số gói có plugin thay thế |

Báo cáo sau khi nhập cho biết từng mục trong tệp của bạn đã bỏ lại. Hãy đọc báo cáo và xem các trang trước khi bấm Áp dụng. Tệp này chứa khóa và mật khẩu: đừng đính kèm vào issue GitHub hay gửi cho ai.
