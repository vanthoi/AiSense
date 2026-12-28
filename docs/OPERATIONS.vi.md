# Vận hành: cập nhật, nhật ký, mật khẩu

[README](../README.vi.md)

## Cập nhật

AiSense hỏi `vanthoi/AiSense` trên GitHub mỗi ngày. Bạn chưa đồng ý thì không cài gì.

- **Trên trang web:** **Hệ thống, Cập nhật, Cập nhật ngay**. Chỉ nhận bản có chữ ký của tác giả. Bản đang chạy được giữ lại; bản mới không khởi động đúng thì AiSense tự quay lại, và trang đó hiện nhật ký cập nhật để biết lỗi ở đâu.
- **Cài tay** (máy đang chạy 0.22.0 trở về trước phải làm một lần, vì chưa có nút cập nhật): tải bản mới, sao lưu (Chẩn đoán, Sao lưu & khôi phục), rồi chạy lệnh dưới đây. Card và cấu hình giữ nguyên; lỗi thì cũng tự quay lại.

```bash
tar xzf aisense-X.Y.Z-linux-amd64.tar.gz && cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh --lang vi
```

Cập nhật xong thì đăng nhập lại. Có hai máy (HA) thì cập nhật máy phụ trước.

## Nhật ký và dung lượng ổ đĩa

- Nhật ký nằm ở **Trạng thái, Nhật ký hệ thống**; tab **Cài đặt** cho biết nhật ký đang chiếm bao nhiêu và chỉnh giữ bao nhiêu ngày, bao nhiêu MB. Bản cài mới giữ 30 ngày.
- Mỗi ngày, nhật ký Ubuntu đã xoay vòng và báo cáo lỗi chương trình cũ hơn số ngày đó được xóa.
- Ổ đầy từ 90%: xóa gói cài đã tải, mọi nhật ký đã xoay vòng, báo cáo lỗi, và thu nhật ký hệ thống còn 200 MB. Không bao giờ xóa cấu hình, bản sao lưu, bản cũ để quay lại và dữ liệu plugin. Dọn rồi vẫn đầy thì chuông sẽ báo.

## Mật khẩu và key

- Mật khẩu quản trị được băm một chiều.
- Mật khẩu PPPoE, khóa VPN, API key của Claude và mật khẩu trong cài đặt plugin được mã hóa (AES-256-GCM) trước khi ghi ra đĩa, kể cả trong các bản cấu hình cũ. Trang web và trợ lý không bao giờ nhận được chúng. Ngoại lệ duy nhất là mã QR hoặc tệp của một thiết bị VPN, chỉ admin mở được.
- Khóa mã hóa gắn với từng máy và được `systemd-creds` bảo vệ. Chép tay file cấu hình sang máy khác vẫn dùng được, nhưng phải nhập lại các mật khẩu này.
- **Sao lưu** (mục Chẩn đoán, Sao lưu & khôi phục) tạo một file dùng được trên mọi máy, mã hóa bằng mật khẩu bạn chọn. Ở máy mới, cài AiSense, nạp file và nhập mật khẩu đó: mọi thứ trở lại, gồm cả các mật khẩu, và cấu hình WAN, LAN chuyển sang card mới. Không có mật khẩu thì không mở được file.
- Cách này bảo vệ bản sao và bản sao lưu file của AiSense. Nó không chống được người đã có quyền root hoặc có bản sao cả ổ đĩa; muốn chống trường hợp sau, hãy mã hóa cả ổ đĩa. Trang Tổng quan cảnh báo khi `sudo` không cần mật khẩu hoặc SSH cho dùng mật khẩu.
- Phiên đăng nhập chỉ dùng được từ địa chỉ đã đăng nhập. Nếu cookie của phiên bị dùng từ nơi khác, phiên kết thúc ngay và được ghi nhật ký.
