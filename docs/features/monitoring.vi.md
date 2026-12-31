# Trạng thái, chẩn đoán và thông báo

[Mọi tính năng](../FEATURES.vi.md) · [English](monitoring.md)

**Menu:** Tổng quan, Trạng thái, Chẩn đoán, Hệ thống.

## Trạng thái
- **Tổng quan:** lưu lượng WAN, trạng thái từng đường truyền, thông tin máy, việc cần chú ý. Các khung kéo thả đổi chỗ và đổi cỡ được; chữ dài được cắt gọn.
- Chọn được khung và cổng muốn hiện ở Tổng quan.
- **Ổ đĩa đang chứa gì** (Trạng thái, Giám sát): dung lượng từng phần, xóa được gói cập nhật đã tải.
- Lưu lượng theo thiết bị: mỗi máy một dòng, IPv4 và IPv6 tách riêng, có ô tìm.
- Trạng thái interface, gateway, dịch vụ (khởi động lại, dừng, nhật ký), máy đã nhận IP, cổng UPnP đang mở, đồ thị lưu lượng và giám sát.
- **Nhật ký hệ thống:** tường lửa (nguồn và cổng bị chặn nhiều nhất, dấu hiệu quét cổng), hệ thống, PPP, wireless, DHCP, DNS, lỗi phần cứng. Lọc, tải về, giữ theo số ngày và dung lượng, gửi tới máy chủ nhật ký. Nhật ký tường lửa có file riêng, đỡ hại đĩa; thời gian ghi đĩa chỉnh được (mặc định 5 giây). Mất điện thì mất phần còn trong RAM.
- **VPN:** ai đang kết nối qua WireGuard, OpenVPN và IPsec, mỗi loại một tab.

## Thiết bị, web và ứng dụng
- **Sơ đồ thiết bị** (Trạng thái, Giám sát, Thiết bị): ai đang dùng đường mạng, chuyển động theo thời gian thực; mỗi máy có loại, tên, tốc độ, tổng hôm nay và 31 ngày qua.
- Máy không gửi tên khi xin địa chỉ (nhiều TV) được hỏi tên trong mạng nội bộ; nhận thêm hãng sản xuất theo địa chỉ MAC. Bạn đặt lại được tên và loại máy.
- **Web và ứng dụng** (mặc định tắt, quản trị viên bật): mỗi máy dùng web, ứng dụng nào, tốn bao nhiêu dung lượng, thời gian, tới tên miền và địa chỉ nào. Chặn được một trang hay ứng dụng cho một máy, có thời hạn hoặc theo giờ. Có cảnh báo khi một máy gửi đi nhiều bất thường. Xem [Vận hành](../OPERATIONS.vi.md).

## Chẩn đoán
- Ping, traceroute, tra DNS, thử cổng.
- ARP/NDP, bảng route, kết nối, socket, tiến trình, quy tắc đang chạy.
- Bắt gói tin (pcap), sức khỏe ổ đĩa (S.M.A.R.T.), khởi động lại và tắt máy.
- Kiểm tra quy tắc: xem [bảo mật](security.vi.md).
- **Báo lỗi:** chọn phần bị lỗi; AiSense gom nhật ký thành một file, che IP công cộng, địa chỉ MAC, email, tên đăng nhập, để đính kèm vào issue trên GitHub.

## Thông báo
Hệ thống, Cài đặt chung, Thông báo: email, Telegram hoặc webhook (Slack, Discord) khi WAN mất hoặc có lại, dịch vụ dừng, ổ đĩa hay bộ nhớ đầy, chặn kẻ tấn công, khởi động lại, UPS. Chuông trên trang chỉ hiện với lỗi nguy hiểm và tấn công nghiêm trọng.

- **Trạng thái, VPN:** ai đang kết nối WireGuard, OpenVPN, IPsec; người đang nối xếp trước, có ô tìm.
