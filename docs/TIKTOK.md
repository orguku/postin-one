# TikTok: Sandbox, thử thật, video demo, nộp duyệt

Làm sau khi https://postin.one chạy và gửi được email (`docs/DEPLOY.md`). Nguồn đọc ngày 27/11/2026 ở cuối trang. **Chưa thử bước nào với TikTok thật.**

## 1. Tạo app

Cần làm trước:

- Tài khoản developer TikTok. TikTok khuyên đăng ký dưới **tổ chức**, không nên dùng tài khoản cá nhân cho app thật. Chủ dự án quyết định.
- Ít nhất một tài khoản TikTok để thử, đặt ở chế độ **riêng tư** (Settings → Privacy → Private account).

Các bước trên https://developers.tiktok.com → Manage apps → Connect an app:

| Trường | Điền |
|---|---|
| App icon | 1024×1024, PNG hoặc JPG, tối đa 5 MB. Dùng logo PostIn.one, không giống thương hiệu khác |
| App name | `PostIn.one`, khớp tên trên website |
| Category | Chọn mục gần nhất với công cụ đăng nội dung. Tài liệu không liệt kê các mục |
| Description | Xem mẫu bên dưới |
| Terms of Service URL | `https://postin.one/terms` |
| Privacy Policy URL | `https://postin.one/privacy` |
| Platform | Web, URL `https://postin.one` |
| Products | Login Kit; Content Posting API, bật **Direct Post** |
| Scopes | `user.info.basic`, `video.publish`, `video.upload`. Không xin thêm |
| Redirect URI (Login Kit, Web) | `https://postin.one/api/oauth/callback/tiktok` |

Mẫu Description, sửa nếu muốn:

> PostIn.one is a web tool for creators and businesses to upload a video, preview it, choose TikTok's posting settings, and publish it to their own TikTok account now or at a scheduled time, or send it to their TikTok inbox to finish in the app.

Sau đó verify domain `postin.one` theo `docs/DEPLOY.md` mục 7.

## 2. Sandbox

1. Trong app, gạt công tắc cạnh tên app sang **Sandbox** → Create Sandbox → đặt tên, chọn clone cấu hình production.
2. Kiểm tra products, scopes, redirect URI giống mục 1 → Apply changes.
3. Sandbox settings → Target users → Add account → đăng nhập tài khoản TikTok thử. Tối đa 10 tài khoản. Tài khoản mới có thể mất tới 1 giờ mới hiện.
4. Lấy Client key và Client secret **của sandbox**. Trên VPS:

```bash
cd /opt/postin-one/deploy && nano .env   # điền TIKTOK_CLIENT_KEY, TIKTOK_CLIENT_SECRET
./up.sh
```

Sandbox không cho đăng công khai. Mọi bài phải chọn **Only me** (`SELF_ONLY`), và tài khoản phải để riêng tư lúc đăng. Tối đa 5 người đăng trong 24 giờ.

## 3. Thử thật: checklist

Ghi kết quả từng dòng (đạt, lỗi kèm thông báo) và gửi lại để tôi sửa code nếu cần.

1. [ ] Kết nối TikTok: màn cấp quyền hiện đúng 3 scope, quay về `/app/channels`, kênh hiện nickname và ảnh.
2. [ ] Soạn bài: form hiện nickname. Dropdown quyền xem không chọn sẵn. Comment, Duet, Stitch không tick sẵn.
3. [ ] Đăng ngay, chế độ Direct Post, Only me: trạng thái đi từ đang đăng sang đã đăng. Video hiện trong tài khoản, ở chế độ riêng tư.
4. [ ] Lên lịch sau 5 phút: đăng đúng giờ.
5. [ ] Gửi vào inbox (`video.upload`): TikTok báo thông báo trong app. Mở thông báo và hoàn tất được.
6. [ ] Chọn "Everyone" khi app chưa audit: phải báo lỗi rõ ràng, không treo. Ghi lại thông báo.
7. [ ] Video dài hơn giới hạn của tài khoản: bị chặn trước khi gửi.
8. [ ] Ngắt kết nối kênh: kênh biến mất. App PostIn.one không còn trong TikTok → Settings → Security → Manage app permissions.
9. [ ] Tắt app giữa lúc upload (`docker compose restart app`), rồi xem kết quả: không có bài trùng.
10. [ ] Sau khoảng 24 giờ: token tự làm mới, đăng tiếp được.

Mục 9 và 10 kiểm chứng các giả định trong README, mục "Hạn chế đã biết".

## 4. Kịch bản video demo

Yêu cầu của TikTok:

- 1 đến 5 video, mỗi video tối đa 50 MB.
- Quay trên **sandbox**.
- Cho thấy trọn luồng và **mọi scope**.
- Thanh địa chỉ phải thấy `postin.one`, khớp Web URL đã khai.

Cách quay:

- Trình duyệt máy tính, cửa sổ khoảng 1280×800, giao diện **tiếng Anh**, không phóng to.
- Quay toàn bộ cửa sổ, kể cả thanh địa chỉ.
- Không cắt ghép giữa các bước.
- Nén nếu cần: `ffmpeg -i in.mp4 -vf scale=1280:-2 -c:v libx264 -crf 28 -preset slow -an out.mp4`.

### Video 1: Đăng thẳng (`user.info.basic`, `video.publish`), khoảng 3 phút

| Bước | Thao tác | Phải thấy |
|---|---|---|
| 1 | Mở `https://postin.one` | Trang chủ đầy đủ. Link Terms và Privacy ở chân trang |
| 2 | Bấm Terms, rồi Privacy, cuộn qua mục TikTok data | Hai trang hoạt động |
| 3 | Đăng nhập | Vào lịch đăng |
| 4 | Channels → Connect TikTok | Trang cấp quyền của TikTok, thấy tên app và các scope |
| 5 | Đồng ý | Quay về PostIn.one, kênh hiện nickname và ảnh (`user.info.basic`) |
| 6 | Tải lên một video MP4 ngắn | Video trong thư viện |
| 7 | Soạn bài, chọn kênh TikTok | Form hiện "Posting to <nickname>" |
| 8 | Mở dropdown quyền xem | Không có giá trị mặc định. Chọn **Only me** |
| 9 | Chỉ ra Comment, Duet, Stitch | Không tick sẵn |
| 10 | Bật công tắc nội dung thương mại, chọn "Your brand", rồi tắt lại | Nút đăng bị khoá khi bật mà chưa chọn mục nào |
| 11 | Sửa caption, thêm hashtag, xem preview | Preview video và caption |
| 12 | Tick câu Music Usage Confirmation | Nút đăng mở khoá. Có dòng báo TikTok cần vài phút xử lý |
| 13 | Bấm đăng ngay | Lịch hiện trạng thái đang đăng, rồi đã đăng |
| 14 | Mở app hoặc web TikTok của tài khoản thử | Video vừa đăng, chế độ chỉ mình tôi |

### Video 2: Gửi vào inbox (`video.upload`), khoảng 1 phút

| Bước | Thao tác | Phải thấy |
|---|---|---|
| 1 | Soạn bài, chọn "Send to my TikTok inbox", tick câu đồng ý, gửi | Trạng thái đã gửi |
| 2 | Mở app TikTok trên điện thoại (quay màn hình điện thoại) | Thông báo trong inbox, mở ra và hoàn tất |

### Video 3: Lên lịch và ngắt kết nối, khoảng 1 phút

| Bước | Thao tác | Phải thấy |
|---|---|---|
| 1 | Lên lịch một bài sau vài phút, sửa rồi huỷ một bài khác | Lịch tuần và tháng |
| 2 | Channels → Disconnect | Báo trước các bài đang chờ sẽ bị huỷ. Kênh biến mất |

## 5. Checklist nộp duyệt

Trước khi bấm Submit, chủ dự án xác nhận từng dòng:

- [ ] https://postin.one chạy HTTPS. Trang chủ đủ phần giới thiệu, tính năng, cách dùng, giá, liên hệ.
- [ ] Link Terms và Privacy thấy ngay ở trang chủ. Privacy mô tả dữ liệu theo từng scope.
- [ ] Chủ dự án đã đọc lại Privacy và Terms. Nên nhờ người có chuyên môn pháp lý.
- [ ] Domain `postin.one` đã verify trong URL properties.
- [ ] App name `PostIn.one`, icon 1024×1024, description như mục 1.
- [ ] Chỉ 3 scope. Products đúng Login Kit và Content Posting API, bật Direct Post.
- [ ] Redirect URI đúng `https://postin.one/api/oauth/callback/tiktok`.
- [ ] Phần giải thích cho reviewer nói từng scope dùng ở đâu (mẫu bên dưới).
- [ ] Video demo 1 đến 3, mỗi video ≤ 50 MB, thấy `postin.one` trên thanh địa chỉ.
- [ ] Checklist thử thật mục 3 đạt.
- [ ] Repo public, link mã nguồn ở chân trang hoạt động.
- [ ] Sao lưu đã chạy ít nhất một lần.

Mẫu giải thích cho reviewer:

> PostIn.one (https://postin.one) is a public web app where creators schedule and publish videos to their own TikTok account.
> - user.info.basic: after Login Kit authorization we show the connected account's display name and avatar on the Channels page and in the composer (video 1).
> - video.publish: Direct Post. Before showing the form we query creator info, display the nickname, list privacy options with no default, keep interaction options unchecked and disabled when the creator turned them off, offer commercial content disclosure, and require the Music Usage Confirmation before upload. The video is sent only after the user's explicit consent, and the status is polled (video 1). Scheduling, editing, canceling and disconnecting are in video 3.
> - video.upload: users can instead send a video to their TikTok inbox and finish it in the TikTok app (video 2).
> The demo was recorded in our sandbox, so posts are private. Video 2's phone part was recorded hours later: sandbox inbox notifications arrived with a delay.

Sau khi được duyệt app, còn bước riêng: **audit Content Posting API**, để bài đăng được công khai. Form ở https://developers.tiktok.com/application/content-posting-api, cần đăng nhập, tôi chưa đọc được nội dung. Form hỏi ước tính lượng sử dụng. Thời gian duyệt app theo TikTok: vài ngày đến hai tuần.

## Nguồn

- https://developers.tiktok.com/doc/getting-started-create-an-app
- https://developers.tiktok.com/doc/add-a-sandbox
- https://developers.tiktok.com/doc/app-review-guidelines
- https://developers.tiktok.com/doc/content-sharing-guidelines
- https://developers.tiktok.com/doc/content-posting-api-get-started
- https://developers.tiktok.com/doc/login-kit-web
- https://developers.tiktok.com/docs/en/getting-started-faq
