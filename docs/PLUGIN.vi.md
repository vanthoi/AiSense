# Quy chuẩn plugin AiSense (API 1)

[English](PLUGIN.md) | Tiếng Việt

Plugin là một chương trình chạy riêng, nói chuyện với AiSense qua một socket. Viết bằng ngôn ngữ nào cũng được. AiSense từ chối gói không đúng quy chuẩn này, cả khi kiểm tra lẫn khi cài.

## Bắt đầu

Chép `examples/plugin-hello` (có sẵn trong gói tải về), sửa `plugin.json` và `run`, rồi:

```bash
aisense plugin check ./my-plugin    # kiểm tra quy chuẩn
aisense plugin pack ./my-plugin     # tạo my-plugin-1.0.0.aisense.tar.gz và file .sha256
```

Tạo một release trên GitHub, đính kèm cả hai file. Người dùng chỉ cần dán `https://github.com/ban/my-plugin` vào trang Plugins. Khi phát triển, dùng nút **Chọn file trên máy** để cài gói chưa phát hành.

Mỗi release chỉ có một file `*.aisense.tar.gz`. Nếu plugin là file biên dịch cho từng loại máy, dùng `pack --arch amd64`, `pack --arch arm64`: AiSense tự chọn file hợp với máy.

## Cấu trúc gói

| File ở thư mục gốc | Bắt buộc | Nội dung |
|---|---|---|
| `plugin.json` | Có | Khai báo, xem dưới |
| `run` | Có | File thực thi, AiSense chạy file này không tham số |
| `README.md` | Có | Plugin làm gì, cách dùng |
| Các file khác | Không | Tối đa 64 MB nén, 256 MB sau giải nén, không chứa liên kết |

## plugin.json

| Trường | Ý nghĩa |
|---|---|
| `api` | Phiên bản API: `1` |
| `id` | Chữ thường, số, gạch nối. Không đổi giữa các bản |
| `name`, `description`, `author` | Hiện cho người dùng |
| `version` | Dạng `1.2.3`, tăng ở mỗi bản |
| `min_core` | Bản AiSense cũ nhất chạy được, dạng `0.1.0` |
| `max_core` | Không bắt buộc. Bản mới nhất hỗ trợ: `0.2` nghĩa là mọi bản 0.2.x |
| `homepage` | Để trống hoặc `https://…` |
| `permissions` | Quyền cần dùng, xem dưới. Chỉ xin quyền thật sự cần |
| `settings` | Danh sách `{key, label, type, default, options}`; `type`: `text`, `password`, `check`, `select` |
| `translations` | Không bắt buộc, cần `min_core` từ `0.3.0`. Xem dưới |
| `menu` | Nhóm menu chứa trang: `system`, `interfaces`, `firewall`, `services`, `vpn`, `status`, `diagnostics`. Để trống: nhóm **Plugin pages** |
| `icon` | `page`, `pulse`, `chart`, `net`, `wall`, `users`, `log`, `lock`, `dns`, `alert`, `stream` |
| `packages` | Tối đa 8 gói cần cài. AiSense cài từ các nguồn apt đang có trên máy sau khi người dùng đồng ý, rồi tắt dịch vụ của gói: plugin tự chạy chương trình trong quyền của mình. Gỡ plugin không gỡ gói |
| `memory_mb` | Giới hạn bộ nhớ, 64 đến 4096; mặc định 256 |

`menu`, `icon`, `packages`, `memory_mb` và hai quyền `capture`, `root` cần `min_core` từ `0.22.0`.

Trường lạ bị từ chối. Khi AiSense cập nhật lên bản ngoài khoảng `min_core` đến `max_core`, plugin **tự bị chặn**, dữ liệu vẫn còn, và chạy lại khi có bản plugin phù hợp.

## Ngôn ngữ

Viết mọi câu bằng **tiếng Anh**, trong `plugin.json` lẫn khi chạy. Bản dịch để trong `translations`, khóa là câu tiếng Anh:

```json
"translations": {"vi": {"Blocked packets": "Gói bị chặn", "Block {0}": "Chặn {0}"}}
```

`{0}`, `{1}` là phần thay đổi. AiSense dịch tên, mô tả, cài đặt, trang và đề xuất theo ngôn ngữ người xem; câu chưa dịch hiện tiếng Anh.

## API

HTTP và JSON qua Unix socket ở biến môi trường `AISENSE_SOCKET`. Mở kết nối mới cho mỗi lần gọi, vì socket được tạo lại khi AiSense khởi động lại. Lỗi trả về mã khác 200 và `{"error": "…"}`.

| Lệnh gọi | Quyền | Kết quả |
|---|---|---|
| `GET /v1/info` | không cần | Phiên bản AiSense, API, quyền của plugin |
| `GET /v1/settings` | không cần | Giá trị cài đặt, đều là chuỗi. Plugin được khởi động lại khi người dùng đổi |
| `PUT /v1/page` | không cần | Thay nội dung trang của plugin |
| `GET /v1/status` | `status` | CPU, RAM, card mạng, địa chỉ |
| `GET /v1/config` | `config` | Interface, alias, quy tắc, port forward đang chạy, không có mật khẩu |
| `GET /v1/logs?minutes=60&action=block&src=&dst=&limit=200` | `logs` | Nhật ký tường lửa, mới nhất trước |
| `POST /v1/proposals` | `propose` | Gửi đề xuất `{title, explanation, operations}` |
| `GET /v1/proposals` | `propose` | Đề xuất của plugin này và trạng thái `open`, `approved`, `rejected` |

Quyền `network` cho plugin kết nối mạng. Không có quyền này thì plugin hoàn toàn không có mạng.

Quyền `capture` cho đọc mọi gói tin (CAP_NET_RAW) kèm quyền `network`; plugin vẫn không có quyền root và không ghi được vào hệ thống.

Quyền `routing` (cần `root` và `min_core` 0.22.1): AiSense mở OSPF trên các card, và cổng TCP 179 cho các láng giềng, theo cài đặt `ospf`, `ospf_cards`, `bgp`, `bgp_neighbors` ("địa chỉ AS, …") của plugin. Xem plugin `frr`.

Quyền `root` cho **toàn quyền** trên máy. Chỉ xin khi không còn cách nào khác: người dùng được cảnh báo rõ và phải xác nhận thêm một lần.

**Trang** gồm các khối, AiSense tự vẽ; không nhận HTML:

```json
{"blocks": [
  {"type": "heading", "text": "…"}, {"type": "text", "text": "…"}, {"type": "notice", "text": "…"},
  {"type": "stats", "items": [{"label": "…", "value": "…"}]},
  {"type": "table", "columns": ["A", "B"], "rows": [["1", "2"]]}
]}
```

Cần `min_core` từ `0.22.0`:

- **Thẻ con:** dùng `{"tabs": [{"title": "…", "blocks": [...]}]}` thay cho `blocks`, tối đa 8 thẻ.
- **Mở trang web của plugin:** `{"type": "link", "text": "Open", "port": 3000, "path": "/", "tls": false}`. Luôn là địa chỉ của chính máy này; plugin chỉ chọn cổng.
- **Quyền `filter`** (cần `network` và `min_core` 0.22.7): `GET /v1/devices` liệt kê thiết bị trong mạng và VPN (`name`, `mac`, `ips`, `vpn`); `PUT /v1/filter` với `{"port": 5300-5399, "devices": [MAC hoặc IP], "cut": [...]}` đưa DNS của `devices` về cổng đó của plugin và cắt Internet của `cut`. Giữ đến khi plugin đổi, bị tắt hoặc gỡ; không nằm trong bản sao lưu. Trang của plugin loại này chỉ quản trị viên xem được.
- **Form** (`min_core` 0.22.7): `{"type":"form","id","key","text","submit","fields":[{"key","label","type","value","help","options":[{"value","label","icon"}]}]}`, mở bằng một nút thành hộp thoại. Kiểu: `text`, `lines`, `check`, `time`, `many`. `GET /v1/actions` trả thêm `values`; `lines` ghép bằng xuống dòng, `many` bằng dấu phẩy. `icon` là tên trong `icons` của trang (SVG dạng base64, vẽ theo màu chữ).
- **Nút trên dòng:** bảng thêm `"keys": ["k1"]` (mỗi dòng một khóa) và `"actions": [{"id": "block", "label": "Block", "confirm": "…"}]`, tối đa 4 nút. Plugin lấy các lần bấm bằng `GET /v1/actions` (trả `[{"id":"block","key":"k1"}]` và xóa hàng đợi). Chỉ quản trị viên bấm được.

**Mức nhật ký:** đặt trước dòng `<3>` cho lỗi, `<4>` cho cảnh báo, ví dụ `<4>cannot reach the server`. Dòng không có tiền tố là thông tin thường.

**Đề xuất** dùng các thao tác `add_rule`, `delete_rule`, `set_rule_enabled`, `set_alias`, `delete_alias`, `add_port_forward`, `delete_port_forward`; xem ví dụ trong plugin mẫu. Plugin không áp dụng được thay đổi: quản trị viên duyệt vào bản nháp rồi mới áp dụng. Tối đa 10 đề xuất chờ duyệt.

## Môi trường chạy

- Người dùng riêng, không có quyền root, không ghi được vào hệ thống. Dữ liệu cần giữ ghi vào thư mục ở biến `STATE_DIRECTORY`; bị xóa khi gỡ plugin.
- Tối đa 256 MB RAM, nửa nhân CPU, 64 tiến trình.
- In ra stdout/stderr để ghi nhật ký; xem ở trang Nhật ký, mục mang tên plugin.
- Thoát với lỗi thì được chạy lại sau 10 giây. Lỗi 10 lần trong 5 phút thì dừng hẳn và báo **Bị lỗi**.
- Gọi AiSense ít nhất một lần mỗi 5 phút, nếu không sẽ bị báo **Không phản hồi**.
- Lệnh gọi bị từ chối (thiếu quyền, sai định dạng) hiện ngay trên trang Plugins để dễ tìm lỗi.

## Gói kèm theo, danh mục và kho phần mềm (từ 0.22.0)

- **Kho phần mềm ngoài Ubuntu:** `"repository": {"url": "https://host/duong-dan/{release}/", "paths": ["x64/", "all/"], "key": "kho.gpg"}` cùng với `packages`. Khóa ký nằm trong gói plugin. Người dùng được cảnh báo và xác nhận thêm; gói của kho xếp dưới Ubuntu; gỡ plugin thì kho bị xóa.
- **Cài đặt kiểu `cards`:** người dùng tích chọn card mạng, plugin nhận tên thiết bị cách nhau bằng dấu phẩy. Giá trị trống thì hộp cài đặt tích sẵn các card `lan*`: plugin phải dùng các card đó khi chưa chọn gì.
- **Đăng danh sách lên GitHub:** đóng gói bằng `aisense plugin pack`, gom vào một thư mục, chạy `aisense plugin catalog <thư-mục> <địa-chỉ-https-tải-các-gói>`, rồi đưa `plugins.json` lên gốc kho và các gói lên đúng địa chỉ đó. Trên trang Plugins, đặt "Danh sách plugin" là `chủ/kho`.
