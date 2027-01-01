# Dự phòng (hai tường lửa)

[README](../README.vi.md) · [English](HA.md)

**Menu:** Hệ thống, Dự phòng (HA). Tường lửa dự phòng dùng chung địa chỉ với tường lửa chính ở mỗi mạng nội bộ (và ở WAN có địa chỉ tĩnh). Tường lửa chính hỏng thì tường lửa dự phòng tiếp quản trong vài giây, giữ cả kết nối đang mở.

## Thiết lập
1. Trên cả hai, thêm một card riêng để nối hai bên, địa chỉ tĩnh (ví dụ 10.255.255.1/30 và 10.255.255.2/30).
2. Trên cả hai, bật dự phòng: chính hay dự phòng, đường nối, địa chỉ bên kia và cùng các địa chỉ chung. Rồi **ghép đôi**: chép **Mã của máy này** của mỗi máy vào ô **Mã của máy bên kia** trên máy còn lại. Không dùng mật khẩu chung: mỗi máy có khóa riêng, hai bên nói chuyện qua TLS 1.3 cổng 3781 chỉ trên đường nối.
3. Trên tường lửa chính, chọn phần cần chép sang: quy tắc, alias, NAT, lịch, băng thông, DHCP, DNS, người dùng, VPN, chặn danh sách và chống tấn công, dịch vụ khác. Nên sửa các phần đó trên tường lửa chính. Nếu chúng bị sửa trên máy dự phòng (kể cả khi máy chính đang tắt), máy chính dừng chép và báo. **Chiều đồng bộ** mặc định là một chiều: không lấy gì từ máy dự phòng, chỉ ghi đè lại. Đặt hai chiều thì được giữ của máy dự phòng hoặc **gộp** (thêm mục mới sau khi bạn duyệt, hỏi từng mục bị sửa, bị xóa hay trùng tên). Bản bị thay được lưu vào lịch sử. Địa chỉ, card, tên máy, admin và cài đặt HA không bao giờ chép.

## Mất Internet: HA tự chuyển sang WAN dự phòng
Có WAN dự phòng thì cặp máy **tự chuyển sang đó** khi đường thứ nhất mất Internet, kể cả lúc dây và tín hiệu vẫn còn. Máy đang chủ ping qua từng WAN và cho lưu lượng đi đường còn chạy; đường thứ nhất có lại thì chuyển về. Máy kia không cần tiếp quản, vì đổi máy không đổi được đường mạng.

Để có việc này: nối đường dự phòng vào cả hai máy và thiết lập ở Hệ thống, Định tuyến (gateway và nhóm gateway).

## Có ai đứng giữa giả danh máy kia rồi đẩy cấu hình sai được không?
**Không.** Cấu hình, tài khoản, trạng thái và danh sách IP đã cấp đi qua **TLS 1.3 bằng khóa riêng của từng máy**, kiểm cả hai chiều. Mỗi máy chỉ tin đúng khóa có mã mà bạn tự tay nhập, nên kẻ đứng giữa không đọc được và cũng không gửi được gì.

Hai thứ khác trên đường nối không được bảo vệ kiểu đó:

| Thứ gì | Bảo vệ | Kẻ xâm nhập làm được gì |
|---|---|---|
| Bảng kết nối đang mở (cổng 3780) | Không mã hóa; chỉ nhận từ địa chỉ máy kia trên đường nối | Nghe được đường nối: thấy địa chỉ và cổng đang dùng. Giả được địa chỉ đó trên đường nối: chèn kết nối giả vào bảng |
| Lời nhận địa chỉ chung (VRRP, trong các mạng có địa chỉ chung) | Không xác thực | Đang ở trong mạng đó: quấy rối việc máy nào giữ địa chỉ |

Cả hai đều không đổi được cấu hình.

### Đường nối: khuyến nghị cáp thẳng, qua switch vẫn được
Hai tường lửa nối với nhau **bằng cáp thẳng hoặc qua switch đều được**. Cáp thẳng là **khuyến nghị, không bắt buộc**: khi đó muốn đọc hay sửa bảng kết nối thì phải đụng được vào sợi cáp, hoặc đã chiếm được một trong hai tường lửa, nên việc bảng không mã hóa không đáng ngại. Nếu đi qua switch, hãy cho đường nối một VLAN riêng trên switch để máy khác không nằm chung.

Bảng chỉ có địa chỉ và cổng, không có nội dung dữ liệu hay mật khẩu. Nhờ nó mà cuộc gọi, tải file không đứt khi tường lửa kia lên thay. pfSense chép bảng này (pfsync) cũng theo cách đó, không mã hóa, và cũng khuyến nghị đường riêng.

VRRP thì phát trong các mạng nội bộ chứ không phải trên đường nối, nên nối bằng cách nào cũng vậy: nó dựa vào việc trong mạng không có thiết bị xấu.

## Cách hoạt động
- Khóa ghép đôi thuộc về từng máy, không nằm trong bản sao lưu: thay máy hay cài lại từ đầu thì chép mã mới sang máy kia (đồng bộ giữa các nơi cũng vậy).
- Cặp cài từ trước 0.22.5 phải ghép đôi một lần sau khi cập nhật; trước đó cấu hình không được chép.
- Tường lửa có WAN mất tín hiệu nhường cho tường lửa còn tín hiệu.
- Chế độ bảo trì để chủ động nhường.
- Tường lửa chính có lại thì giành lại quyền, hoặc để tường lửa dự phòng tiếp tục.
- Máy đã nhận IP và VPN nối hai nơi đi theo bên đang làm chủ.

Chưa hỗ trợ: địa chỉ IPv6 chung. Hai bên dùng cùng phiên bản AiSense.
