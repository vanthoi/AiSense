# Trợ lý AI

[Mọi tính năng](../FEATURES.vi.md) · [English](ai-assistant.md)

**Menu:** Hệ thống, Trợ lý AI.

Trợ lý là phần **tùy chọn**. Không nhập API key thì không có gì được gửi đi và tường lửa vẫn chạy đủ mọi tính năng. Có key rồi, AI cũng chỉ **đọc và soạn đề xuất**; người quản trị mới là người áp dụng.

## Bật trợ lý

1. Bấm **Nhà cung cấp**, chọn Claude (Anthropic), ChatGPT (OpenAI) hoặc Gemini (Google), dán API key của bạn. Trang có hướng dẫn **Cách lấy API key** kèm đường dẫn của từng hãng.
2. Chọn mô hình ở ô cạnh nút Gửi (danh sách lấy từ hãng).
3. Gõ câu hỏi bằng lời thường rồi **Gửi**. Lần đầu, mỗi người dùng phải đọc **Trợ lý thấy gì và làm được gì** và bấm **Đồng ý và gửi**. Nút **Dữ liệu nào được gửi cho AI?** cho xem lại bất cứ lúc nào.
- Key được mã hóa trên máy, không hiển thị lại, gỡ được bằng nút gỡ key. Nên dùng key riêng cho AiSense và đặt hạn mức chi tiêu; phí do hãng tính cho bạn.

## Hỏi được gì

- "Vì sao máy 192.168.1.50 không vào được cổng 8080?"
- "Đêm qua có ai dò cổng từ Internet không?"
- "Tạo mạng cho khách chỉ được ra Internet, không thấy mạng nội bộ."
- "Chuyển cổng 443 vào máy 192.168.1.20, chỉ cho một địa chỉ của công ty."

## Từ câu hỏi đến thay đổi thật

1. AI đọc những gì cần cho câu hỏi; trang hiện đang làm gì (đọc cấu hình, tìm trong nhật ký…).
2. Nó soạn **đề xuất**: tên, giải thích và rủi ro, từng thao tác, và **Chính xác thì đổi gì** (giá trị cũ → giá trị mới, do AiSense tính từ cài đặt chứ không theo lời AI), kèm cảnh báo của AiSense.
3. Bạn bấm **Xem trước** (đưa vào bản nháp), **Bỏ qua** hoặc **Xóa**. Cần mật khẩu thì bạn tự gõ, AI không được biết.
4. Trang tương ứng mở ra. Bạn bấm **Áp dụng**, thử mạng, rồi mới **Giữ cấu hình này**. Không giữ kịp thì cấu hình cũ tự quay lại.

## AI đọc được gì

|AI có thể đọc|Gồm|
|---|---|
|Cấu hình|Card mạng và interface, alias, quy tắc, NAT, DHCP, DNS, định tuyến, VPN và các cài đặt khác nó được phép đổi|
|Trạng thái|Địa chỉ, CPU, RAM, số kết nối, kết quả kiểm tra quy tắc, thay đổi từ ngoài|
|Đường Internet|Trạng thái, địa chỉ được ping, độ trễ, mất gói|
|Thông tin các máy (**hỏi phép**)|Tên, địa chỉ IP và MAC, hãng, tốc độ, lượng tải|
|Kết nối (**hỏi phép**)|Nhật ký tường lửa (tối đa 200 dòng mỗi lần), thiết bị và nơi nối VPN|
|Plugin|Tên, trạng thái và cài đặt, trừ ô mật khẩu|
- AI chỉ đọc khi trả lời câu bạn gửi, và chỉ phần nó cần.
- Mục ghi **hỏi phép** là thông tin về người dùng: câu hỏi cần tới thì hiện bảng ghi rõ sẽ gửi gì. Cho phép thì giữ cho cả cuộc trò chuyện; không gửi thì AI trả lời mà không xem.
- **Được xóa trước khi gửi:** mật khẩu, tài khoản PPPoE, API key, token, khóa riêng và khóa dùng chung của VPN, địa chỉ cập nhật DDNS.
- **Vẫn được gửi:** địa chỉ IP (cả IP công cộng của bạn), địa chỉ MAC, tên thiết bị, tên miền, tên người dùng và mô tả bạn đã gõ.

> Dữ liệu đi thẳng từ tường lửa của bạn tới hãng AI bạn chọn, theo điều khoản của hãng đó; không gửi cho tác giả AiSense hay ai khác. Đừng gõ mật khẩu vào câu hỏi. Mạng không được phép đưa thông tin ra ngoài thì đừng bật trợ lý.

## AI làm được và không làm được

|Việc|AI|
|---|---|
|Soạn thay đổi về mạng, VLAN, Wi-Fi, DHCP, DNS, quy tắc, NAT, VPN, nhiều WAN, giới hạn băng thông, chặn địa chỉ…|Chỉ đề xuất|
|Tự áp dụng hay tự giữ cấu hình|Không|
|Chạy lệnh trên máy|Không|
|Tài khoản quản trị, truy cập web, SSH, lệnh hẹn giờ, chứng chỉ, nguồn cập nhật|Không đổi được|
|Plugin|Chỉ hướng dẫn cần đặt gì|
- Nội dung nhật ký, tên máy có thể do kẻ tấn công tạo ra để dụ AI. Vì vậy AI không có quyền tự làm; hãy đọc kỹ mục **Chính xác thì đổi gì** trước khi Áp dụng.
- AI có thể trả lời sai. Coi đề xuất như ý kiến của người phụ việc, không phải kết luận.

## Cuộc trò chuyện

- Một cuộc trò chuyện dùng chung cho cả máy: quản trị viên khác nhìn thấy được, người chỉ có quyền xem cũng đọc được nhưng không hỏi được.
- Không ghi xuống đĩa: khởi động lại dịch vụ, bấm **Cuộc trò chuyện mới** hoặc đổi hãng là mất.
