# AiSense được kiểm thử như thế nào

[English](TESTING.md)

Trang này ghi lại đã thử gì, thử ra sao, bài nào đạt và phần nào **chưa** thử. AiSense còn mới: đã thử trên máy ảo và network namespace, và đang dùng hằng ngày trên một mini PC thật. Hãy giữ sẵn đường quay lại tường lửa cũ.

## Các mức thử

| Mức | Làm gì | Cách chạy |
|---|---|---|
| Unit test | Cấu hình, sinh quy tắc, giao thức, API web, kiểm soát truy cập (359 hàm thử; vài bài cần máy chủ RADIUS hoặc LDAP thật) | `make test` |
| Thử mạng | Gói tin thật đi qua nftables, dnsmasq, WireGuard, OpenVPN, strongSwan thật trong network namespace tạm, không cần root | `make e2e` |
| Thử trang web | Trình duyệt không màn hình thao tác các trang, cỡ máy tính và cỡ điện thoại | kịch bản chạy trên máy phát triển, chưa công khai |
| Máy ảo | Ubuntu 26.04 trên VMware, gồm cả cặp hai tường lửa | bằng tay và bằng kịch bản |

Phần thử mạng gồm: tường lửa cơ bản, chống tấn công, WireGuard, IPv6, nhiều WAN (kể cả hai router trùng địa chỉ), site-to-site, WAN chập chờn và hoàn tác, tự cứu khi bản cập nhật hệ thống làm hỏng, danh sách chặn, UPnP, IGMP, OpenVPN, IPsec, NAT, cài đặt nâng cao, lưu lượng theo thiết bị, Let's Encrypt, captive portal và PPPoE server.

## Trên phần cứng thật

| Máy | Sử dụng |
|---|---|
| Mini PC: Intel Core i3-N305 (8 nhân), RAM 16 GB, SSD NVMe 256 GB, 3 cổng 2,5 GbE (Intel I226-V) và 2 cổng SFP+ 10 GbE (Intel 82599ES); Ubuntu 26.04.1 LTS, kernel 7.0 | Chạy liên tục làm tường lửa thật |

Đã thử trên máy này: WireGuard từ điện thoại dùng 5G, điện thoại tra tên qua DNS của AiSense trong đường hầm. Khởi động lại PPPoE khi đang dùng: IPv4 và IPv6 chạy lại sau khoảng 10 giây, tên Dynamic DNS được cập nhật, thiết bị VPN nối lại được.

## Bản 0.22.8 (02/01/2027)

Thử trên máy ảo; riêng việc cập nhật đã thử cả trên máy thật.

| Bài thử | Kết quả |
|---|---|
| Toàn bộ bài thử mạng | 703 đạt, không lỗi |
| Lưu lại mọi form sửa mà không đổi gì, trên cấu hình dùng gần hết tính năng | Tìm ra một lỗi (Wi-Fi), đã sửa |
| Xóa cấu hình rồi Áp dụng: không còn sót file dịch vụ | Đạt |
| Xóa quy tắc cho phép hoặc chuyển tiếp cổng: kết nối của nó bị cắt, kết nối khác vẫn giữ | Đạt |
| Ubuntu cập nhật thư viện PPPoE dùng, PPPoE vẫn giữ kết nối | Đạt |
| Cập nhật trên máy thật, có khởi động lại PPPoE theo yêu cầu | Đạt: PPPoE nối lại sau vài giây |

## Bản 0.22.7 (02/01/2027)

Thử trên máy ảo.

| Bài thử | Kết quả |
|---|---|
| Toàn bộ bài thử mạng | 685 đạt, không lỗi |
| Mạng khách trên VLAN: cấp địa chỉ, chặn trang quản trị, SSH và mạng nội bộ, cho phép máy in, giới hạn tốc độ, giờ theo lịch | Đạt |
| Gắn rồi gỡ VLAN, PPPoE, bridge, LAGG, GRE, GIF, PPPoE server | Đạt, không còn sót |
| Thông báo máy lạ qua webhook | Đạt |
| Trang được khóa trong lúc AiSense khởi động lại | Đạt |
| Nâng cấp 0.22.6 lên 0.22.7 | Đạt |

## Bản 0.22.5 và 0.22.6 (31/12/2026 và 01/01/2027)

| Bài thử | Kết quả |
|---|---|
| Toàn bộ bài thử mạng, bản 0.22.6 cuối | 686 đạt, không lỗi |
| Cài không cần Internet trên Ubuntu sạch cài từ ISO; mở 58 trang trên giao diện | Đạt, không trang nào lỗi |
| Nâng cấp 0.22.5 lên 0.22.6 không cần Internet; cặp hai máy, máy phụ trước | Đạt, vai trò chính/phụ giữ nguyên |
| Bản sao lưu tạo bằng 0.22.0, 0.22.4, 0.22.5 nạp vào 0.22.6 trên hệ mới | Đạt: áp dụng được, không lệch cài đặt nào, người dùng còn đủ (alias, quy tắc, mở cổng, IP cố định, IP ảo, WireGuard, tên DNS) |
| Bản sao lưu 0.22.6 mang theo mã voucher của captive portal | Đạt |
| "Cắt kết nối đang mở" của quy tắc chặn, bằng gói tin thật | Đạt |
| DNS mã hóa không trả lời: chuyển tạm sang DNS thường rồi mã hóa trở lại | Đạt: vẫn tra được tên |
| Cập nhật khi mã PPPoE không đổi thì không ngắt kết nối PPPoE | Đạt |
| WireGuard địa chỉ tự tạo: máy có cả IPv4 và IPv6 chọn IPv6 trước (Linux) | Đạt |
| Khởi động lại PPPoE trên máy thật khi đang dùng | Đạt: địa chỉ IPv6 của WAN đổi, tên Dynamic DNS được cập nhật, địa chỉ trong VPN giữ nguyên, thiết bị nối lại |
| Trang quản trị trước người chưa đăng nhập và tài khoản chỉ xem | Đạt: mọi API từ chối người chưa đăng nhập; tài khoản chỉ xem không thay đổi được gì và không nhận được mật khẩu hay khóa riêng; yêu cầu từ trang web khác bị từ chối; sai mật khẩu 5 lần thì bị khóa |

## Đợt thử ngày 27/12/2026 (bản 0.22.1)

Môi trường: Ubuntu 26.04.1 LTS, kernel 7.0, hai máy ảo VMware, mỗi máy 4 card mạng.

**Tự động:** unit test, cả 20 bài thử mạng và các bài thử trang web (gán card, nhiều WAN, các trang chung, VPN, IPv6, danh sách chặn, dự phòng) đều đạt.

### Dự phòng hai máy (HA)

**Mọi bài thử dự phòng hai máy đã chạy đều đạt**, kể cả các đợt sau ở phía dưới. Vài trường hợp chưa thử trên cặp máy ghi ở mục [Chưa thử](#chưa-thử).

| Bài thử | Kết quả |
|---|---|
| Máy chính chép cấu hình sang máy phụ; địa chỉ, tên máy và cài đặt HA của máy phụ giữ nguyên | Đạt |
| Máy đang chủ chết: máy kia nhận địa chỉ chung | Đạt, khoảng 3 giây |
| Card WAN của máy đang chủ mất tín hiệu | Đạt, khoảng 8 giây |
| Bật và tắt chế độ bảo trì | Đạt |
| Giành lại quyền chủ (preempt) | Đạt |
| Danh sách IP đã cấp qua DHCP đi theo máy đang chủ | Đạt (tệp lease được chép) |
| Cài hai gói mà HA cần qua API web | Đạt |
| Khởi động lại AiSense không làm địa chỉ chung chuyển máy | Đạt |
| Máy thứ ba gọi vào các địa chỉ dành riêng cho cặp | Bị từ chối |

### Sự cố

| Bài thử | Kết quả |
|---|---|
| Mất điện (reset cứng máy ảo), năm lần, có lúc đang lưu cấu hình vừa được chép sang | Đạt: máy lên lại, cấu hình không hỏng |
| Đầy kín ổ đĩa trên máy phụ, rồi đổi cấu hình, khởi động lại và cắt điện | Đạt: giữ cấu hình cũ, báo lỗi, dịch vụ chạy lại, giải phóng chỗ xong thì cấu hình tự được chép |
| Nâng cấp 0.22.0 lên 0.22.1 bằng `install.sh` | Đạt: giữ cấu hình, plugin cần bản mới tự chạy lại |
| Quét cổng địa chỉ WAN của cả hai máy từ bên ngoài | Không cổng nào mở trong các cổng phổ biến đã thử |
| Chạy liên tục 24 giờ, hai máy HA (không có tải lớn) | Đạt: không dịch vụ nào của AiSense khởi động lại, vai trò không đổi, số file mở ổn định, không ghi lỗi mới. Bộ nhớ dịch vụ chính trên máy đang chủ tăng từ 145 lên 173 MB, máy phụ giữ khoảng 160 MB||

### Lỗi tìm thấy và đã sửa trong đợt này

- Nếu nối hai máy trực tiếp bằng cáp, máy chính tắt thì máy phụ sẽ không nhận việc, vì đường nối giữa hai máy bị theo dõi. Nay không theo dõi nữa.
- Khởi động lại AiSense kéo theo khởi động lại keepalived, làm địa chỉ chung chuyển sang máy kia vô ích.

### Lỗi nhỏ đã biết

- Đĩa đầy thì cùng một lỗi được ghi log mỗi 15 giây.

## Kiểm tra bảo mật

| Kiểm tra | Kết quả |
|---|---|
| Mặc định chỉ nhận quản trị từ bên trong; WAN không mở gì | Đạt (quy tắc và quét cổng) |
| Lúc khởi động không nạp được quy tắc đã lưu | Theo thiết kế: chặn hết, chỉ còn quản trị từ bên trong (unit test) |
| Đổi quy tắc không bao giờ hở: bảng mới thay bảng cũ trong một bước | Theo thiết kế |
| Trang web khác không gửi lệnh đổi cấu hình được; cookie phiên có HttpOnly, Secure, SameSite=Strict | Đạt |
| Nhập sai mật khẩu nhiều lần thì địa chỉ bị chặn (web và SSH) | Đạt |
| Nhét chuỗi cố thoát khỏi dòng hoặc dấu nháy vào 298 ô chữ trong cấu hình: không chuỗi nào lọt vào tệp sinh ra theo cách đó | Đạt (bài thử tự động) |
| Gói plugin có đường dẫn đi ra ngoài hoặc có liên kết thì bị từ chối | Đạt (unit test) |
| Plugin vượt giới hạn bộ nhớ thì bị dừng thay vì tràn sang swap | Đạt |

## Đợt thử ngày 28/12/2026 (máy ảo, bản 0.22.1)

| Bài thử | Kết quả |
|---|---|
| Khởi động lại máy chính khi đang có cuộc gọi giả lập, luồng tải liên tục và nhiều kết nối mới | Đạt sau khi sửa lỗi đứt kết nối khi máy chính giành lại quyền: không mất gói, luồng tải không đứt |
| Cắt điện máy chính (tắt cứng) rồi bật lại, cùng tải trên | Đạt: khựng 2,8 đến 3,2 giây, mất 1,5% gói cuộc gọi, 1 kết nối mới lỗi, luồng tải không đứt |
| Vào và ra chế độ bảo trì khi có tải | Đạt: không mất gói |
| Địa chỉ chung trên WAN dùng IP tĩnh | Đạt |
| Cập nhật qua trang web, bản tốt | Đạt |
| Cập nhật qua trang web, bản cố ý làm hỏng | Đạt: tự quay về bản cũ, trang báo lý do, nhật ký ghi lỗi |
| Ổ đĩa đầy thật (95%) | Đạt: xóa nhật ký cũ và gói đã tải, không đụng nhật ký đang ghi, vẫn đầy thì báo ở chuông |
| Cập nhật Ubuntu từ trang web và từ trình cài | Đạt |

## Các bài thử dự phòng sau đó (máy ảo)

| Bài thử | Kết quả |
|---|---|
| Đường hầm IPsec nối nơi khác, chuyển sang máy kia của cặp | Đạt sau khi sửa: mất 1 gói |
| Ghép đôi bằng mã và chép giữa hai máy (0.22.5) | Đạt, 77/77 mục kiểm |

## Chưa thử

- Kết nối PPPoE thật chuyển sang máy kia (mới có unit test).
- Đường hầm WireGuard và OpenVPN tới nơi khác trên cặp máy (mới có unit test).
- Chịu tải nặng trên phần cứng thật.

## Dự phòng chưa hỗ trợ

- Địa chỉ IPv6 dùng chung.
- Plugin và cài đặt của plugin chưa được chép sang máy phụ, và plugin vẫn chạy trên máy đang chờ.

## Giới hạn bảo mật đã biết

- Cấu hình truyền giữa hai tường lửa được mã hóa và xác thực (TLS 1.3, khóa ghép đôi), kẻ đứng giữa không đẩy cấu hình vào được. Dự phòng hai máy còn dùng VRRP, giao thức này không có xác thực thật: thiết bị xấu nằm cùng mạng với địa chỉ chung có thể làm cả hai tường lửa nhả địa chỉ đó. Bảng kết nối truyền giữa hai máy không mã hóa; khuyến nghị nối cáp thẳng (qua switch vẫn được), khi đó việc này không đáng ngại ([vì sao](HA.vi.md#đường-nối-khuyến-nghị-cáp-thẳng-qua-switch-vẫn-được)).
- Plugin được cấp toàn quyền thì làm được mọi thứ trên tường lửa. AiSense không duyệt mã plugin.
- Plugin ntopng ban đầu có mật khẩu `admin`; cài xong hãy đăng nhập và đổi ngay.

## Báo lỗi

Mở issue trên GitHub và đính kèm log tải từ Trạng thái > Nhật ký hệ thống > AiSense (nút tải về). Log không chứa mật khẩu hay khóa, nhưng hãy xem lại trước khi đăng vì có thể lộ địa chỉ trong mạng của bạn.
