# YouTube: Google Cloud, thử thật, video demo, xác minh

Nguồn đọc ngày 3/12/2026, liệt kê ở cuối trang. Project Google Cloud thuộc **email công việc** của chủ dự án (chủ dự án chọn 3/12/2026). Thử thật ngày 3/12/2026 với kênh Spunki Battle: bước 1 đến 9 đạt, kết quả ở `docs/BAN-GIAO.md`. Đã chuyển In production và nộp xác minh 5/12/2026 (video https://youtu.be/HCxFp3b3FdY); trạng thái ở `docs/BAN-GIAO.md`.

## Điều cần biết trước

- Từ 2/11/2026, video tải lên qua `videos.insert` từ project chưa xác minh **không còn bị ép riêng tư**. Một số tài khoản vẫn có thể mặc định riêng tư, nên app luôn gửi `privacyStatus` người dùng chọn.
- Hạn mức mặc định của cả project: **100 lượt `videos.insert` mỗi ngày**, chung cho mọi người dùng. Chỉ cần audit khi muốn tăng.
- Chế độ **Testing**: tối đa 100 test user, refresh token **hết hạn sau 7 ngày**. Sau 7 ngày kênh không làm mới được token và bị gỡ ở lần kiểm tra kế tiếp.
- Chế độ **In production nhưng chưa xác minh**: người dùng thấy màn "unverified app", app nhận tối đa 100 người dùng mới.
- Danh sách scope chính thức không ghi `youtube.upload` và `youtube.readonly` là sensitive. Nhãn trong Cloud Console (mục Data Access) là câu trả lời cuối cùng. Nếu là sensitive thì phải xác minh scope (tối đa khoảng 10 ngày).
- Mỗi tài khoản Google giữ tối đa 100 refresh token cho một client ID; token mới làm token cũ nhất mất hiệu lực.

## 1. Xác minh domain trong Search Console

1. Mở https://search.google.com/search-console bằng email công việc → Add property → **Domain** → `postin.one`.
2. Google đưa một bản ghi TXT. Thêm ở Cloudflare, tên `@`. **Không xoá** bản ghi TXT `tiktok-developers-site-verification` và TXT SPF đang có. Đã xác minh 3/12/2026; giữ bản ghi `google-site-verification` vĩnh viễn.
3. Bấm Verify. Có thể phải chờ vài phút.

Người xác minh phải là Owner hoặc Editor của project Google Cloud ở bước 2.

## 2. Tạo project và bật API

1. https://console.cloud.google.com → tạo project `postin-one`.
2. APIs & Services → Library → **YouTube Data API v3** → Enable.

## 3. Màn đồng ý (Google Auth Platform)

| Mục | Điền |
|---|---|
| User type | External |
| App name | `PostIn.one`. Không dùng chữ "YouTube" hay biến thể trong tên |
| User support email | email công việc |
| App logo | `docs/brand/icon-120.png` (120×120, đã tải lên 3/12/2026) |
| Application home page | `https://postin.one` |
| Privacy policy | `https://postin.one/privacy` |
| Terms of service | `https://postin.one/terms` |
| Authorized domains | `postin.one` |
| Developer contact | email công việc |

**Data Access** → Add or remove scopes → chọn đúng hai scope:

- `https://www.googleapis.com/auth/youtube.upload`
- `https://www.googleapis.com/auth/youtube.readonly`

Chụp màn hình bảng scope gửi lại: cột phân loại (non-sensitive / sensitive / restricted) quyết định có phải xác minh scope không.

**Audience** → để **Testing** trong lúc thử → Add users → tài khoản Google sở hữu kênh thử.

## 4. OAuth client

Credentials → Create credentials → OAuth client ID:

- Application type: **Web application**, tên `postin-one-web`.
- Authorized redirect URI: `https://postin.one/api/oauth/callback/youtube`.
- Không cần Authorized JavaScript origins.

Nhập vào VPS (không dán secret vào chat):

```bash
ssh -i ~/.ssh/postinone_ed25519 ubuntu@15.235.255.46
sudo -i
cd /opt/postin-one/deploy
read -rp  'YOUTUBE_CLIENT_ID: ' id
read -rsp 'YOUTUBE_CLIENT_SECRET: ' secret; echo
sed -i "s|^YOUTUBE_CLIENT_ID=.*|YOUTUBE_CLIENT_ID=$id|; s|^YOUTUBE_CLIENT_SECRET=.*|YOUTUBE_CLIENT_SECRET=$secret|" .env
unset id secret
./up.sh
```

Nếu `.env` chưa có hai dòng đó, thêm `YOUTUBE_CLIENT_ID=` và `YOUTUBE_CLIENT_SECRET=` trước khi chạy `sed`.

## 5. Thử thật: checklist

Dùng kênh thử. Video thử có thể công khai, nên mặc định chọn **Private**.

1. [x] Kết nối YouTube: màn đồng ý hiện tên PostIn.one và đúng 2 quyền. Quay về `/app/channels`, kênh hiện tên, ảnh và logo YouTube (bấm vào mở đúng kênh).
2. [x] Đăng ngay, Private: trạng thái từ đang đăng sang đã đăng. Video có trong YouTube Studio với đúng tiêu đề, mô tả, Private, "not made for kids".
3. [x] Unlisted và "made for kids": YouTube Studio hiện đúng.
4. [x] Đánh dấu nội dung AI: YouTube Studio hiện nhãn nội dung đã chỉnh sửa.
5. [x] Hẹn giờ vài phút sau: gửi đúng giờ.
6. [x] Sau hơn 1 giờ: access token tự làm mới, đăng tiếp được.
7. [x] Khởi động lại app khi đang upload: không tạo hai video.
8. [x] Disconnect: báo trước bài đang chờ bị huỷ; kênh biến mất; PostIn.one không còn trong danh sách ở https://security.google.com/settings/security/permissions.
9. [x] Thu hồi ở trang bảo mật Google khi kênh còn kết nối: lần kiểm tra kế tiếp gỡ kênh (có thể chờ tới 7 ngày, hoặc ép `checked_at` cũ trong database).
10. [ ] Tài khoản Google không có kênh: báo lỗi rõ ràng, không tạo kênh rỗng.

## 6. Video demo cho xác minh

Yêu cầu của Google:

- Tiếng Anh, giao diện PostIn.one tiếng Anh.
- Thấy trọn luồng OAuth: màn đồng ý có **tên app**, thanh địa chỉ có **client ID**.
- Thấy app dùng từng scope.
- Tải lên YouTube ở chế độ **Unlisted**, dán link vào form xác minh.

| Bước | Thao tác | Phải thấy |
|---|---|---|
| 1 | Mở https://postin.one, đăng nhập | Domain trên thanh địa chỉ |
| 2 | Channels → Connect YouTube | Thanh địa chỉ `accounts.google.com/...client_id=...` |
| 3 | Chọn tài khoản, đồng ý | Tên PostIn.one, 2 quyền |
| 4 | Quay về Channels | Tên, ảnh kênh, logo YouTube (`youtube.readonly`) |
| 5 | New post → chọn kênh YouTube, nhập tiêu đề, chọn Private, trả lời câu hỏi trẻ em, tick đồng ý, Post now | Trạng thái đã đăng (`youtube.upload`) |
| 6 | Mở YouTube Studio | Video vừa đăng, đúng tiêu đề và Private |
| 7 | Channels → Disconnect | Kênh biến mất |

Kinh nghiệm lần quay 5/12/2026:

- Quay trong cửa sổ Guest của Chrome, chỉ đăng nhập tài khoản dùng để thử, để màn chọn tài khoản không lộ email khác.
- Màn Google phải là tiếng Anh. Lần quay đầu ra tiếng Việt vì Chrome và tài khoản Google đặt tiếng Việt.
- Khi chỉ có một tài khoản, Google từng nhảy thẳng sang `signin/oauth/delegation`, link có `client_id` nằm sau đoạn `part=` rất dài nên không thấy được. `prompt=select_account consent` buộc Google hiện "Choose an account", link `accountchooser?access_type=offline&client_id=...` có `client_id` gần đầu.
- Google nhận file `.webm` quay bằng GNOME, không cần chuyển sang MP4.

Mẫu giải thích scope (bản đã nộp, ghép thành một đoạn, 632/1000 ký tự):

> PostIn.one (https://postin.one) is a web app where creators upload a video once and schedule it to their own YouTube channel.
> - youtube.upload: when the user schedules a post, we upload that video to their channel with the title, description, visibility, made-for-kids and altered-content choices they made. We do not edit or delete existing videos. A narrower scope does not exist for uploading.
> - youtube.readonly: we read only the authorized channel's ID, title and thumbnail, to show which channel is connected and to link back to it. We do not read other videos, comments or analytics. youtube.upload alone cannot read the channel's name.

## 7. Chuyển In production và nộp xác minh

1. Audience → **Publish app** (In production).
2. Branding: nộp brand verification (Google ghi thường 2–3 ngày làm việc).
3. Nếu scope là sensitive: Verification Center → nộp kèm link video demo và mẫu giải thích (tối đa khoảng 10 ngày).

Có một báo cáo không chính thức trên diễn đàn Google rằng trong lúc chờ xác minh scope, người dùng mới bị chặn cấp quyền. Nộp khi ít người cần kết nối mới.

## 8. Audit để tăng hạn mức

Chỉ làm khi số video đăng lên YouTube gần 100 mỗi ngày. Form: https://support.google.com/youtube/contact/yt_api_form. Audit kiểm tra việc tuân thủ Terms và Developer Policies, có thể yêu cầu tài khoản dùng được mọi tính năng.

## Đã đáp ứng trong code

- Terms: người dùng đồng ý tuân theo YouTube Terms of Service (III.A.1).
- Privacy: nêu dùng YouTube API Services, link Google Privacy Policy, dữ liệu theo từng scope, link thu hồi https://security.google.com/settings/security/permissions, câu Limited Use (III.A.2).
- Disconnect xoá ngay dữ liệu và thu hồi token (III.D.2, trong 7 ngày).
- Kiểm tra lại kênh mỗi khoảng 7 ngày: làm mới tên và ảnh, gỡ kênh khi quyền đã bị thu hồi (III.E.4.c, trong 30 ngày).
- Form đủ tối thiểu: tiêu đề, mô tả, public/unlisted/private (Required Minimum Functionality).
- Logo YouTube có link về kênh ở trang Kênh và form soạn bài (Branding Guidelines). File `web/public/youtube-icon.png` phải là bản gốc từ https://brand.youtube/youtube-icon/, không đổi màu, không chỉnh sửa.

## Nguồn

- https://developers.google.com/youtube/v3/docs/videos/insert
- https://developers.google.com/youtube/v3/revision_history
- https://developers.google.com/youtube/v3/getting-started
- https://developers.google.com/youtube/v3/guides/quota_and_compliance_audits
- https://developers.google.com/youtube/terms/developer-policies
- https://developers.google.com/youtube/terms/branding-guidelines
- https://developers.google.com/youtube/terms/required-minimum-functionality
- https://developers.google.com/identity/protocols/oauth2
- https://developers.google.com/identity/protocols/oauth2/scopes
- https://developers.google.com/identity/protocols/oauth2/production-readiness/sensitive-scope-verification
- https://developers.google.com/identity/protocols/oauth2/production-readiness/brand-verification
- https://support.google.com/cloud/answer/13463073
- https://support.google.com/cloud/answer/13464321
- https://support.google.com/cloud/answer/15549945
- https://support.google.com/cloud/answer/7454865
