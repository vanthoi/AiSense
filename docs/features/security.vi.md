# AiSense tự bảo vệ

[Mọi tính năng](../FEATURES.vi.md) · [English](security.md)

**Menu:** Hệ thống, Cài đặt chung (tab SSH); Chẩn đoán, Kiểm tra quy tắc.

- Trang quản trị chạy HTTPS cổng 8443; quản trị từ WAN đóng, trừ khi bạn mở.
- Máy chủ web chạy bằng người dùng không có quyền; phần đổi tường lửa chỉ nhận qua socket nội bộ và kiểm tra từng yêu cầu.
- Giới hạn đăng nhập sai; mật khẩu lưu dạng băm, key và mật khẩu nhà cung cấp lưu mã hóa.
- **SSH:** tắt, chỉ dùng key hoặc cả mật khẩu, đổi cổng, key theo tài khoản. Đổi làm mình bị khóa thì tự quay lại.
- **Khóa SSH:** khóa có sẵn trong các tài khoản Ubuntu được liệt kê trên trang SSH; bạn chấp nhận từng khóa bằng tay, từ đó chỉ khóa trong danh sách được nhận. Khóa lạ được cảnh báo (chuông, Tổng quan, thông báo) và xóa được khỏi Ubuntu ngay tại đó.
- Đăng nhập SSH và lệnh chạy quyền root được ghi thêm vào tệp riêng, ép xuống đĩa ngay.
- **Chứng chỉ:** tự ký mặc định, dùng của bạn, hoặc Let's Encrypt xác minh bằng DNS (chưa thử với tên miền thật).
- **Kiểm tra quy tắc:** ai sửa quy tắc từ ngoài thì khôi phục, ghi giờ và dòng bị đổi, gửi thông báo nếu đã cài. Từ bản 0.22.5: phát hiện sau khoảng một giây và ghi chương trình đã sửa (PID, người dùng nếu còn chạy); vẫn so lại mỗi phút. Không chặn được người đã có quyền root. Giới hạn: hoàn tác không cắt kết nối đã mở; xóa cả bảng quy tắc thì mất lệnh cấm tạm; người có quyền root vẫn tắt được AiSense.
- Bản cập nhật Ubuntu lỗi thì tự quay lại, kể cả khi mất mạng. Không nạp được quy tắc thì WAN giữ tắt chứ không mở toang.

## Thu hẹp những gì máy trong LAN chạm được

Quy tắc "LAN đi mọi nơi" gồm cả chính tường lửa. Công ty, hoặc mạng có khách, nên đóng bớt:
1. Cài đặt chung: điền **Chỉ các địa chỉ này được quản trị** (từ bản 0.22.5). Máy khác không tới được SSH và trang web.
2. Tường lửa › Rules, tab LAN, thêm lên trên cùng: **Cho** tới "tường lửa này" cổng 53 (DNS), rồi **Chặn** mọi thứ tới "tường lửa này". DHCP vẫn chạy.
3. Để Ubuntu tự cập nhật bảo mật, khởi động lại khi có kernel mới, và cập nhật AiSense: bản vá của ngôn ngữ Go nằm trong bản AiSense mới.

> Đóng bớt chỉ giảm chỗ để thử, không bảo đảm là không có lỗ hổng. Mạng có khách nên đặt khách ở VLAN riêng.

- **Chỉ có một cổng LAN?** Không cần cổng riêng để quản trị: máy trong LAN đầu tiên vào được SSH và trang web, dù nhận IP qua DHCP hay đặt tay. Nếu dùng danh sách được quản trị, hãy **Cố định IP** cho máy quản trị trước (IP cấp tự động có thể đổi), hoặc điền cả dải mạng. LAN thứ hai và VLAN muốn quản trị thì cần quy tắc cho phép.
- **Đổi lớp mạng LAN khi có danh sách quản trị:** thêm lớp mạng mới vào danh sách trước, rồi mới đổi IP. Làm ngược thì trang web hỏi lại lúc lưu; nếu vẫn áp dụng, máy ở lớp mới không bấm Giữ được và cấu hình tự quay về.
