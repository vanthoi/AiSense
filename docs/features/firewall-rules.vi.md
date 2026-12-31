# Luật tường lửa, alias và lịch

[Mọi tính năng](../FEATURES.vi.md) · [English](firewall-rules.md)

**Menu:** Tường lửa: Rules, Alias, Lịch.

## Luật
- Mỗi interface một thẻ, xét từ trên xuống; luật khớp đầu tiên quyết định. Không luật nào cho phép thì bị chặn.
- **Luật nổi** áp cho nhiều interface và được xét trước.
- Hành động: cho phép, chặn (im lặng) hoặc từ chối (trả lời ngay). Chiều vào hoặc ra.
- IPv4, IPv6 hoặc cả hai; TCP, UDP, ICMP hoặc mọi giao thức; nguồn và đích là địa chỉ, mạng hoặc alias; cổng.
- Chọn gateway, lịch, ghi chú, bật/tắt, ghi nhật ký cho từng luật.

- Nguồn và đích chọn được "tất cả trừ".
- Giới hạn số kết nối: tổng, mỗi địa chỉ, và số mới mỗi phút (luật và port forward).
- **Không có cửa ngầm:** trang Rules và NAT hiện cả những gì AiSense tự mở, chặn và chuyển hướng (chỉ xem), mỗi dòng ghi rõ chức năng nào tạo ra.

## Alias
Đặt tên cho một nhóm địa chỉ, mạng, tên miền hoặc cổng. Sửa alias thì mọi luật dùng nó đổi theo. Tên miền được tra lại sau vài phút.

## Lịch
Ngày trong tuần và giờ, kể cả qua nửa đêm. Luật chỉ tính trong giờ đó.

## Đổi cấu hình an toàn
Lưu đưa thay đổi vào bản nháp. **Áp dụng** cho chạy thử; không bấm **Giữ cấu hình này** kịp thời (60 giây, 180 giây khi đổi địa chỉ) thì cấu hình cũ quay lại. Khởi động lại máy cũng quay lại.

## Nâng cao
Hệ thống, Cài đặt chung, Nâng cao: số kết nối tối đa, thời gian giữ kết nối, lọc route tĩnh, TFTP proxy, Don't-Fragment, IP ID ngẫu nhiên, offload của card.
