# PostIn.one

Lên lịch đăng video lên mạng xã hội. Backend viết bằng Go.

Giấy phép **AGPL-3.0** (xem `LICENSE`). Dự án dựa trên [Postiz](https://github.com/gitroomhq/postiz-app), viết lại bằng Go. PostIn.one là dự án độc lập, không liên kết với Postiz hay TikTok.

## Trạng thái

| Phần | Trạng thái |
|---|---|
| API: đăng ký, đăng nhập, xoá tài khoản | Có |
| Xác minh email, quên mật khẩu, email báo bài lỗi (SMTP) | Có, **chưa thử với nhà cung cấp email thật** |
| Chống lạm dụng: giới hạn đăng ký và đăng nhập, xoá tài khoản chưa xác minh sau 48 giờ, dừng upload khi đĩa gần đầy | Có |
| Media MP4, giới hạn 250 MB, hạn mức 2 GB, tự xoá 24 giờ sau khi đăng, 3 ngày sau khi bài lỗi hoặc bị huỷ | Có, lưu trên ổ đĩa |
| TikTok: kết nối, đăng thẳng, gửi vào inbox, hẹn giờ | Có. Đã thử trên Sandbox thật: kết nối, đăng thẳng riêng tư. Inbox và hẹn giờ chưa kiểm chứng xong |
| Frontend React: đăng nhập, soạn bài TikTok, calendar, video, kênh, tài khoản | Có, tiếng Việt và tiếng Anh |
| Website công khai, Privacy, Terms | Có, **bản nháp cần đọc lại** |
| Đăng ảnh, R2 | Chưa |
| Facebook Page: kết nối nhiều Trang, đăng video | Có, **chưa thử với Facebook thật** |
| YouTube: kết nối kênh, tải video lên | Có, **chưa thử với YouTube thật** |

## Chạy local

Cần Go 1.27, Node 22.6 trở lên, pnpm, Docker và `make`.

Khi chưa đặt `SMTP_URL`, email được in ra log server: lấy link xác minh ở đó.

```bash
cp .env.example .env
# điền ENCRYPTION_KEY, tạo bằng: openssl rand -base64 32
make run     # build web rồi chạy tại http://localhost:8090
make test    # PostgreSQL riêng, test Go, test và build web
```

Khi sửa giao diện: để `make run` chạy, rồi `cd web && pnpm dev`. Đăng nhập và API dùng được qua Vite; kết nối kênh cần `BASE_URL` trỏ đúng địa chỉ đang mở.

PostgreSQL chạy trong container `postinone-db`, cổng 5460.

## Deploy

Docker, Caddy (HTTPS), PostgreSQL và sao lưu restic nằm trong `deploy/`. Hướng dẫn từng bước: `docs/DEPLOY.md`. TikTok Sandbox, video demo và nộp duyệt: `docs/TIKTOK.md`.

## API

Gửi và nhận JSON. Đăng nhập bằng cookie phiên.

| Method và đường dẫn | Việc |
|---|---|
| `POST /api/register` `{email, password, is_adult}` | Đăng ký |
| `POST /api/email/verify` `{token}`, `POST /api/email/resend` | Xác minh email, cần đăng nhập đúng tài khoản. Chưa xác minh thì không kết nối kênh, tải video, lên lịch được |
| `POST /api/password/forgot` `{email}`, `POST /api/password/reset` `{token, password}` | Đặt lại mật khẩu |
| `POST /api/login`, `POST /api/logout` | Đăng nhập, đăng xuất |
| `GET /api/me`, `DELETE /api/me` `{password}` | Tài khoản, xoá tài khoản |
| `GET /api/channels` | Danh sách kênh |
| `POST /api/channels/connect/{platform}` | Trả về URL cấp quyền |
| `GET /api/channels/{id}/options` | Thông tin tài khoản mới nhất cho form đăng |
| `DELETE /api/channels/{id}` | Ngắt kết nối, xoá token |
| `GET /api/media`, `POST /api/media` (multipart `file`) | Thư viện video |
| `GET /api/media/{id}/file`, `DELETE /api/media/{id}` | Xem, xoá |
| `GET /api/posts?from=&to=`, `GET /api/posts/{id}` | Lịch đăng, một bài |
| `PUT /api/posts/{id}` `{caption, settings, publish_at}` | Sửa bài đang chờ |
| `GET /api/platforms` | Nền tảng đã cấu hình |
| `POST /api/posts` `{request_id, channel_id, media_id, caption, settings, publish_at}` | Lên lịch. `request_id` do client sinh, gửi lại không tạo bài mới. Bỏ `publish_at` thì đăng ngay |
| `DELETE /api/posts/{id}` | Huỷ bài chưa gửi nội dung |
| `GET /api/about` | Giấy phép và link source |

Cài đặt Facebook: `title`. Cài đặt YouTube: `title`, `privacy` (`public`, `unlisted`, `private`), `made_for_kids` (`yes`, `no`), `ai_generated`, `consent`. Redirect URI của mỗi nền tảng: `<BASE_URL>/api/oauth/callback/<tên>`.

Cài đặt TikTok trong `settings` khi tạo bài: `mode` (`direct` hoặc `inbox`), `privacy_level`, `allow_comment`, `allow_duet`, `allow_stitch`, `disclose`, `your_brand`, `branded_content`, `ai_generated`, `consent`.

## Thư viện ngoài

| Thư viện | Giấy phép |
|---|---|
| `github.com/jackc/pgx/v5` và `pgpassfile`, `pgservicefile`, `puddle` | MIT |
| `golang.org/x/crypto`, `x/sync`, `x/text` | BSD-3-Clause |
| Web: `react`, `react-dom` | MIT |
| Font: Be Vietnam Pro, qua `@fontsource/be-vietnam-pro` | OFL-1.1 |
| Công cụ build web: `vite`, `@vitejs/plugin-react`, `@types/*` | MIT |
| Công cụ build web: `typescript` | Apache-2.0 |

Xem thiết kế tại `docs/THIET-KE.md`.

## Facebook và YouTube: phải kiểm chứng trước khi dùng thật

- **Facebook:** tài liệu đọc được không mô tả đầy đủ luồng upload theo phần cho Page (`start`, `transfer`, `finish`). Code giả định chỉ `finish` mới công khai bài, và đọc trạng thái qua `status.video_status` cùng `publishing_phase.status`. Phải thử trên Page thật, nhất là trường hợp upload dở.
- **Facebook:** chỉ liệt kê Trang bạn quản lý trực tiếp (không xin `business_management`). Không thu hồi được quyền cho riêng một Trang.
- **YouTube:** mặc định cả project chỉ có **100 lượt `videos.insert` mỗi ngày**, chia cho mọi người dùng. Muốn tăng phải qua audit.
- **YouTube:** theo lịch sử phiên bản ngày 2/11/2026 và trang `videos.insert`, video từ project chưa xác minh không còn bị ép riêng tư. Tài khoản của người dùng vẫn có thể có mặc định riêng; app chưa đối chiếu chế độ hiển thị thực tế với lựa chọn.
- **YouTube:** “Published” nghĩa là YouTube đã nhận video. Sau đó video vẫn có thể bị từ chối (trùng lặp, bản quyền) mà app không biết.
- **YouTube:** logo YouTube có link về kênh hiện ở trang Kênh và form soạn bài. File `web/public/youtube-icon.png` phải là bản gốc tải từ https://brand.youtube/youtube-icon/.
- **Facebook:** chưa xử lý mã lỗi `1363037` (tiếp tục từ vị trí server báo), nên mất phản hồi giữa chừng làm hỏng lượt upload; bài không bị đăng.
- **YouTube:** khi màn đồng ý ở chế độ Testing, refresh token hết hạn sau 7 ngày (tài liệu Google), kênh sẽ bị coi là thu hồi và bị gỡ. Chuyển In production trước khi cho người dùng thật kết nối. Các bước ở `docs/YOUTUBE.md`.
- Thu hồi quyền YouTube áp dụng cho cả tài khoản Google, nên các kênh khác dùng cùng tài khoản đó cũng phải kết nối lại.
- Upload YouTube gửi một lần, không nối tiếp khi đứt.

## Hạn chế đã biết

- Chống đăng ký ảo mới ở mức cơ bản, chưa có CAPTCHA. Người dùng nhiều địa chỉ mạng vẫn tạo được nhiều tài khoản và khiến hệ thống gửi thư tới nhiều địa chỉ người khác. Mỗi địa chỉ nhận tối đa 5 link mỗi loại trong 24 giờ.
- Thư đang chờ gửi không được lưu: tắt server đột ngột sẽ mất, người dùng phải bấm gửi lại.
- Gửi lại link xác minh gần mốc 48 giờ không kéo dài thời hạn xoá tài khoản.
- Bộ đếm giới hạn nằm trong bộ nhớ, mất khi khởi động lại. Sau reverse proxy phải đặt `CLIENT_IP_HEADER`.
- Người cố tình dùng nhiều địa chỉ mạng vẫn có thể làm một tài khoản bị giới hạn đăng nhập khi liên tục nhập sai. Đặt lại mật khẩu xoá giới hạn.
- Đăng ký trả lời "email đã có tài khoản", nên dò được email nào đã đăng ký.
- Thông báo lỗi từ server và lý do bài lỗi chỉ có tiếng Anh.
- Khi TikTok chưa audit app, bài chỉ đăng được ở chế độ riêng tư; giao diện chưa giải thích điều này trước khi TikTok từ chối.
- Link mã nguồn chỉ hiện khi đặt `SOURCE_URL`. Site `https` không khởi động nếu thiếu.
- Privacy ghi sao lưu mỗi ngày, giữ 14 ngày. Đổi lịch hoặc số ngày trong `deploy/backup.sh` thì phải sửa Privacy.
- Giới hạn 250 MB, 2 GB, 24 giờ và 3 ngày được ghi cứng trong văn bản web; đổi cấu hình (`MAX_VIDEO_MB`, `QUOTA_MB`, `KEEP_DONE_HOURS`, `KEEP_FAILED_HOURS`) thì phải sửa văn bản.

- Chưa thử với TikTok thật hoặc Sandbox. Các giả định về API cần kiểm chứng: upload dở dang không tạo bài, gọi init lặp lại không tạo bài, lượt init bỏ dở có tính vào hạn mức hay không, định dạng trả về khi thu hồi quyền.
- **Chưa nên mở đăng ký công khai:** chưa xác minh email, chưa chống tạo tài khoản hàng loạt, chưa kiểm tra dung lượng đĩa còn trống. Giới hạn tần suất tính theo địa chỉ kết nối, nên sau reverse proxy mọi người dùng chung một hạn mức.
- Bài chuyển `failed` vì không rõ kết quả vẫn có thể được TikTok đăng muộn. Người dùng phải kiểm tra trước khi đăng lại.
- Ngắt kết nối khi đang upload: lượt upload dừng ở nhịp lease kế tiếp (tối đa khoảng 30 giây) và có thể kịp đăng.
- Token bị TikTok báo không hợp lệ trước hạn chưa được làm mới ngay.
- Kết nối kênh thất bại giữa chừng chưa thu hồi quyền vừa được cấp.
- Mọi file được gửi với kiểu `video/mp4`; file MOV chưa bị chặn riêng.
- Server chỉ lưu `consent: true`, chưa lưu nội dung câu đồng ý mà người dùng đã thấy.
- Độ dài video đọc từ header của file, có thể bị giả; TikTok kiểm tra lại.
