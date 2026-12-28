# Những thay đổi

[English](CHANGELOG.md) | Tiếng Việt

## 0.22.2 (29/12/2026)

**Mới**
- Thống kê ẩn danh: mỗi ngày AiSense gửi cho tác giả một mã ngẫu nhiên và số phiên bản. Máy chủ ghi quốc gia và không lưu địa chỉ IP. **Mặc định bật**, cả khi cập nhật từ bản cũ; tắt ở Cài đặt chung, mục "Thống kê ẩn danh". Trang đó ghi rõ gửi những gì.

## 0.22.1 (28/12/2026)

**Mới**
- SNMP cho phần mềm giám sát; máy phụ HA tự cài gói còn thiếu.
- Trang **Báo lỗi** (Chẩn đoán): chọn phần bị lỗi, AiSense gom nhật ký thành một file (che IP công cộng, MAC, email, tên đăng nhập) để đính kèm vào issue trên GitHub.
- Trang Giới thiệu; giấy phép miễn phí, không mua bán.
- Sửa nút Xóa bị tàng hình ở nhiều trang.
- Cập nhật Ubuntu ngay trên trang Cập nhật, có nhật ký và hướng dẫn việc cần làm sau đó; trình cài hỏi có cập nhật Ubuntu trước không.
- Nhập pfSense: thêm bridge, LAGG, đường hầm GRE/GIF và VLAN chưa gán; bạn chọn card cho từng cổng.
- Outbound NAT: bốn chế độ hiện sẵn kèm mô tả, có nút Lưu riêng, và bảng "Luật tự động" cho biết máy đang đổi địa chỉ thế nào.
- Nhập pfSense: thêm IPsec, OpenVPN (máy chủ và kết nối đi ra) và WireGuard, giữ nguyên khóa nên máy cũ kết nối tiếp. Người dùng không được nhập.
- Nhập pfSense: thêm Wake-on-LAN, UPnP, IGMP proxy, captive portal, máy chủ PPPoE và giới hạn băng thông. Trình nhập thấy cả card trống trong máy.
- VPN WireGuard trên cặp HA: chỉ máy đang làm chủ chạy, nên kết nối không bị kéo sang máy kia.
- HA: kết nối đang mở (xem video, tải tệp) không còn bị đứt khi máy chính bật lại và giành quyền. Máy vừa bật xin máy kia gửi lại mọi kết nối, và chờ 15 giây mới giành quyền.
- HA: máy phụ không còn mất Internet khi WAN có địa chỉ chung; không còn báo nhầm ổ đĩa bị khóa.
- Thanh tiến trình khi cập nhật Ubuntu và AiSense; nhật ký ghi bản mới tải từ đâu. Trang không còn ô nhập máy chủ cập nhật.
- Nút "Thêm thời gian" trong 10 giây cuối khi đang chạy thử cấu hình.
- Trợ lý AI soạn được hầu hết cài đặt: xem bảng cũ → mới, bấm Xem trước để mở đúng trang, rồi tự bấm Áp dụng. Mật khẩu do bạn nhập. AI được cho biết từng trường cần nhập gì.
- Dự phòng hai máy (HA).
- Cập nhật từ trang web, gói có chữ ký, tự quay lại bản cũ khi lỗi.
- Chuông cảnh báo: ổ đĩa, bộ nhớ, nhiệt độ CPU, dịch vụ không khởi động được, máy tắt đột ngột, cập nhật lỗi, dò mật khẩu.
- Tự dọn ổ đĩa: xóa nhật ký cũ mỗi ngày, dọn mạnh khi ổ đầy từ 90%. Bản cài mới giữ nhật ký 30 ngày.
- Nhật ký cập nhật, nhật ký cài plugin, nhật ký lỗi phần cứng (tab Máy); hiện dung lượng nhật ký.
- Biểu tượng khởi động lại, dừng, cài đặt, nhật ký ở đầu mỗi trang.
- Lưu lượng theo thiết bị, chứng chỉ Let's Encrypt, UPS (NUT), plugin Suricata.

**Sửa**
- Trợ lý AI tạo được mạng mới (VLAN, LAN, WAN, Wi-Fi), nhìn thấy card chưa dùng, dùng được lịch tạo trong cùng đề xuất; đề xuất đọc dễ hơn.
- Nút **Xem** của cảnh báo rule bị sửa hoặc cấu hình hỏng mở nhầm trang Tổng quan thay vì trang Kiểm tra rule.
- Việc xoay nhật ký hằng ngày không còn lỗi trên máy cài plugin OSPF & BGP mà không có `rsyslog`.
- Chữ rõ hơn: LAGG dùng LACP là gộp băng thông; trang dự phòng gọi là tường lửa thay vì máy.
- HA có địa chỉ chung ở WAN: máy phụ không còn mất Internet.
- Không còn báo nhầm ổ đĩa bị khóa, hay lỗi ổ đĩa vì ổ mềm/CD trống.
- Cổng mạng chưa cấu hình không còn tự xin địa chỉ IP khi cắm dây.
- Không còn báo nhầm "Kernel không có driver WireGuard/PPPoE".
- Bật dịch vụ từ bản nháp (trợ lý, khôi phục, nhập pfSense): bấm Áp dụng sẽ hỏi cài gói còn thiếu; trước đây dịch vụ không chạy.
- Luật chặn do trợ lý đề xuất được đặt lên đầu; trước đây nằm sau luật cho phép tất cả nên không có tác dụng.
- Không còn cho đặt hai interface trùng lớp mạng; cảnh báo khi WAN nhận địa chỉ trùng lớp mạng LAN.
- Cập nhật danh sách chặn khởi động lại DHCP/DNS một lần thay vì nhiều lần.
- Nhật ký bị giữ trong RAM sau khi ổ đầy nay tự ghi lại xuống đĩa.
- Cài gói lỗi thì giữ nguyên lỗi thật của `apt`.
- Plugin ntopng ghi đĩa ít hơn nhiều.
- Mất Internet thì báo bằng câu dễ hiểu thay vì lỗi kỹ thuật.

**Lưu ý khi nâng cấp**
- Máy chạy 0.22.0 phải cài tay một lần; sau đó mới cập nhật được từ trang web.
- Máy nâng cấp giữ nguyên cài đặt nhật ký; muốn giữ 30 ngày thì tự đặt.

**Chưa thử trên máy thật**
- Let's Encrypt và UPS.
