# Thiết kế bản Go

## Cấu trúc

- `cmd/server`: một tiến trình chạy cả API và worker.
- `internal/app`: HTTP, xác thực, media, bài đăng, worker, database.
- `internal/platform`: interface chung. Mỗi nền tảng là một package con. Code chung không rẽ nhánh theo tên nền tảng.
- `internal/secret`: mã hoá token (AES-256-GCM). `internal/mp4`: đọc độ dài video.
- Thư viện ngoài: `pgx` (MIT), `golang.org/x/crypto` (BSD-3). Còn lại là thư viện chuẩn.

## Hàng đợi

Bảng `posts` chính là hàng đợi (thay cho River). Worker nhận bài đến hạn bằng `FOR UPDATE SKIP LOCKED` và giữ một lease. Mọi lần ghi sau đó phải khớp mã lease, nên worker mất lease không ghi đè được.

Trạng thái: `scheduled` → `publishing` → `published` | `inbox` | `failed`, hoặc `canceled`.

## Chống đăng trùng

Nền tảng chia việc đăng thành `Start` (nhận mã đăng, chưa có nội dung nào được gửi) và `Upload` (gửi file).

1. `Start` xong thì **lưu mã đăng trước**, rồi mới `Upload`.
2. Nếu tiến trình chết trước khi lưu mã: chưa gửi byte nào, nên gọi lại `Start` là an toàn.
3. Khi đã có mã: **không bao giờ gọi `Start` lần nữa**. Chỉ hỏi trạng thái.
4. Nếu upload dở dang hoặc quá hạn mà không rõ kết quả: chuyển `failed` và yêu cầu người dùng kiểm tra trên nền tảng. Người dùng tự quyết định đăng lại.

Quy tắc này cho nền tảng phải bảo đảm: không gửi đủ file thì không có bài nào được đăng. Mỗi nền tảng mới phải kiểm chứng điều này.

Bổ sung:

- Mỗi yêu cầu tạo bài có `request_id` duy nhất, nên bấm đúp không tạo hai bài.
- Một chunk lỗi 5xx hoặc lỗi mạng được gửi lại tối đa 3 lần trên cùng link upload.
- Thời hạn 1 giờ chờ kết quả tính từ lúc upload xong, và cần ít nhất 3 lần hỏi trạng thái.
- Huỷ bài được phép khi chưa có mã đăng: worker mất lease nên không lưu được mã và không upload.

Quy tắc theo nền tảng:

| Nền tảng | `Start` trả về | Điều làm bài công khai |
|---|---|---|
| TikTok | `publish_id` | Nhận đủ file |
| Facebook Page | `video_id` | Lệnh `finish`, gửi một lần sau khi đủ file |
| YouTube | Địa chỉ phiên resumable và dung lượng | Nhận đủ byte cuối |

Một lần cấp quyền có thể trả về nhiều tài khoản. Kênh được kiểm tra lại khoảng mỗi tuần; chỉ bằng chứng chắc chắn là quyền đã bị thu hồi (`platform.ErrRevoked`) mới xoá kênh.

## Tuỳ chọn đổi sau khi lên lịch

Server kiểm tra quy tắc hai lần: lúc lên lịch và ngay trước khi đăng, đều bằng thông tin tài khoản mới nhất. Không còn hợp lệ thì chuyển `failed` kèm lý do. Server không tự đổi lựa chọn của người dùng.

## Xoá dữ liệu

- Ngắt kết nối: thu hồi quyền ở nền tảng (nếu được), xoá hẳn token, huỷ bài đang chờ.
- Xoá tài khoản: xoá hẳn mọi dòng của người dùng và các file.

## Chưa làm trong đợt đầu

Frontend, website công khai, quên mật khẩu, email, đăng ảnh, lưu trữ R2, tự xoá video sau 7 ngày, Facebook Page, YouTube.
