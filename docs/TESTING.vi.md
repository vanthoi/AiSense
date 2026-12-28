# AiSense được kiểm thử như thế nào

[English](TESTING.md)

Trang này ghi lại đã thử gì, thử ra sao, bài nào đạt và phần nào **chưa** thử. AiSense còn mới: đã thử trên máy ảo và network namespace, chưa được dùng hằng ngày lâu dài trên phần cứng thật. Hãy giữ sẵn đường quay lại tường lửa cũ.

## Các mức thử

| Mức | Làm gì | Cách chạy |
|---|---|---|
| Unit test | Cấu hình, sinh rule, giao thức, API web, kiểm soát truy cập (khoảng 210 hàm thử; vài bài cần máy chủ RADIUS hoặc LDAP thật) | `make test` |
| Thử mạng | Gói tin thật đi qua nftables, dnsmasq, WireGuard, OpenVPN, strongSwan thật trong network namespace tạm, không cần root | `make e2e` |
| Thử trang web | Trình duyệt không màn hình thao tác các trang, cỡ máy tính và cỡ điện thoại | kịch bản chạy trên máy phát triển, chưa công khai |
| Máy ảo | Ubuntu 26.04 trên VMware, gồm cả cặp hai tường lửa | bằng tay và bằng kịch bản |

Phần thử mạng gồm: tường lửa cơ bản, chống tấn công, WireGuard, IPv6, nhiều WAN (kể cả hai router trùng địa chỉ), site-to-site, WAN chập chờn và hoàn tác, tự cứu khi bản cập nhật hệ thống làm hỏng, danh sách chặn, UPnP, IGMP, OpenVPN, IPsec, NAT, cài đặt nâng cao, lưu lượng theo thiết bị, Let's Encrypt, captive portal và PPPoE server.

## Đợt thử ngày 27/12/2026 (bản 0.22.1, chưa phát hành)

Môi trường: Ubuntu 26.04.1 LTS, kernel 7.0, hai máy ảo VMware, mỗi máy 4 card mạng.

**Tự động:** unit test, cả 20 bài thử mạng và các bài thử trang web (gán card, nhiều WAN, các trang chung, VPN, IPv6, danh sách chặn, dự phòng) đều đạt.

### Dự phòng hai máy (HA)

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
- Trang Tổng quan cho biết đĩa đã dùng bao nhiêu nhưng không cảnh báo khi gần đầy.

## Kiểm tra bảo mật

| Kiểm tra | Kết quả |
|---|---|
| Mặc định chỉ nhận quản trị từ bên trong; WAN không mở gì | Đạt (rule và quét cổng) |
| Lúc khởi động không nạp được rule đã lưu | Theo thiết kế: chặn hết, chỉ còn quản trị từ bên trong (unit test) |
| Đổi rule không bao giờ hở: bảng mới thay bảng cũ trong một bước | Theo thiết kế |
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

## Chưa thử

- Kết nối PPPoE thật chuyển sang máy kia (mới có unit test).
- Đường hầm VPN tới nơi khác trên cặp máy (mới có unit test).
- Dùng hằng ngày lâu dài trên phần cứng thật.

## Dự phòng chưa hỗ trợ

- Địa chỉ IPv6 dùng chung.
- Plugin và cài đặt của plugin chưa được chép sang máy phụ, và plugin vẫn chạy trên máy đang chờ.
- WAN còn tín hiệu nhưng mất Internet thì không chuyển máy.

## Giới hạn bảo mật đã biết

- Dự phòng hai máy dùng VRRP, giao thức này không có xác thực thật: thiết bị xấu nằm cùng mạng với địa chỉ chung có thể làm cả hai tường lửa nhả địa chỉ đó. Trạng thái kết nối truyền giữa hai máy không được mã hóa. Hãy nối hai máy bằng cáp trực tiếp và không dùng chung đường này.
- Plugin được cấp toàn quyền thì làm được mọi thứ trên tường lửa. AiSense không duyệt mã plugin.
- Plugin ntopng ban đầu có mật khẩu `admin`; cài xong hãy đăng nhập và đổi ngay.

## Báo lỗi

Mở issue trên GitHub và đính kèm log tải từ Trạng thái > Nhật ký hệ thống > AiSense (nút tải về). Log không chứa mật khẩu hay khóa, nhưng hãy xem lại trước khi đăng vì có thể lộ địa chỉ trong mạng của bạn.
