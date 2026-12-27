# Phát hành AiSense và plugin

Số phiên bản có dạng `X.Y.Z`: `Z` khi sửa lỗi, `Y` khi thêm chức năng, `X` khi thay đổi lớn.

## Hai kho

| Kho | Chứa gì | AiSense đọc gì |
|---|---|---|
| `vanthoi/AiSense` | mã nguồn, bản phát hành | release mới nhất, để báo cập nhật |
| `vanthoi/AiSense-Plugins` | `plugins.json`, các gói plugin, README | `plugins.json`, để hiện danh sách |

Cả hai phải **công khai**. Không đưa lên thư mục `dev/` (ghi chú, máy thử, mật khẩu thử); `.gitignore` đã loại nó.

## Phát hành AiSense

1. Sửa `VERSION := X.Y.Z` trong `Makefile`.
2. Kiểm thử: `go vet ./... && go test ./...`, `make e2e`, rồi thử trên máy ảo, gồm cả nâng cấp từ bản trước.
3. `make release` tạo `dist/aisense-X.Y.Z-linux-amd64.tar.gz` và `.sha256`.
4. Đưa mã lên: `git add . && git commit -m "AiSense X.Y.Z" && git push`.
5. GitHub, **Releases, Draft a new release**: tag `vX.Y.Z` (bắt buộc đúng dạng này), đính kèm hai file, ghi điểm mới, **Publish release**.

Không đánh dấu "pre-release": AiSense chỉ thấy release mới nhất không phải nháp hay pre-release.

## Phát hành plugin

Mỗi plugin là một thư mục `plugins/<id>/` gồm `plugin.json`, `run` (chạy được), `README.md`.

**Nhiều plugin trong một kho:** mỗi plugin có thư mục và `plugin.json` riêng, nằm **bên trong gói** của nó nên không đụng nhau. Trong kho chỉ có một `plugins.json` (có chữ **s**) là danh sách chung, do `make catalog` tự tạo, không sửa tay:

```
plugins/ntopng/plugin.json      ->  ntopng-1.0.0.aisense.tar.gz  \
plugins/ten-khac/plugin.json    ->  ten-khac-1.0.0.aisense.tar.gz  >  plugins.json
```

Tên thư mục phải trùng `id` trong `plugin.json`, nhờ vậy không có hai plugin trùng `id` (`go test` kiểm tra).

1. Sửa plugin thì **tăng `version`** trong `plugin.json`. Không thay nội dung của một số đã phát hành.
2. Nếu dùng chức năng mới của AiSense, đặt `min_core` tương ứng.
3. Kiểm tra: `dist/aisense plugin check plugins/<id>`, rồi cài thử trên máy ảo bằng cách tải file lên trang Plugins.
4. `make catalog` tạo lại toàn bộ `dist/catalog/`.
5. Tải **mọi file trong `dist/catalog/`** lên gốc kho `AiSense-Plugins` (Add file, Upload files).
6. Chờ vài phút (GitHub lưu đệm), mở trang Plugins: plugin mới hoặc nút Cập nhật sẽ hiện.

Gỡ một plugin khỏi danh sách: xóa thư mục của nó trong `plugins/`, chạy lại `make catalog`, tải lên. Máy đã cài vẫn dùng tiếp.

## Thứ tự khi plugin cần bản AiSense mới

Phát hành AiSense trước, plugin sau.
