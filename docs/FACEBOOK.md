# Facebook Page: app Meta, thử thật, App Review

Nguồn đọc ngày 5/12/2026, liệt kê ở cuối trang. Chủ dự án chọn (5/12/2026) **chưa làm Business Verification**: app ở chế độ Development, chỉ người có vai trò trong app (admin, developer, tester) kết nối được Page. Người dùng khác bấm Connect Facebook sẽ gặp thông báo của Meta rằng app chưa mở.

## Điều cần biết trước

- Graph API mới nhất là **v27.0** (4/11/2026), code đang dùng bản này.
- Quyền: `pages_show_list`, `pages_read_engagement`, `pages_manage_posts`. `publish_video` chỉ dành cho video trực tiếp.
- **Standard Access**: chỉ người có vai trò trong app dùng được. **Advanced Access** (cho mọi người): cần App Review **và** Business Verification (bắt buộc từ 1/2/2023). Không còn thấy đường xác minh cho cá nhân trong tài liệu hiện hành.
- Host `graph-video.facebook.com` đã bị Meta ngừng khuyến nghị cho upload; code dùng `graph.facebook.com` từ 5/12/2026.
- Luồng upload `upload_phase=start/transfer/finish` vẫn có trong trang tham chiếu `/page/videos`, nhưng hướng dẫn mới chỉ mô tả Resumable Upload API (`/{app-id}/uploads`, cần User token mà app không giữ). Thử thật trước; chỉ đổi luồng nếu luồng cũ lỗi.
- `finish` đăng bài ngay (`published` mặc định `true`). Ô "Lưu nháp, không đăng" gửi `published=false`: video thành bản nháp chỉ quản trị viên Trang thấy; app coi là xong khi `video_status` là `ready` (trạng thái "Đã lưu nháp", dùng chung trạng thái `inbox` của TikTok). Reference của bài nháp có đuôi ` draft`. Giới hạn theo mã lỗi của Video API: tối đa 2 GB, 40 phút.
- Page token lấy từ long-lived user token không hết hạn theo thời gian, nhưng vẫn có thể bị vô hiệu (đổi mật khẩu, gỡ app, mất quyền trên Page).
- Meta khuyên dùng Facebook Login for Business với `config_id`. Code đang gửi `scope`; nếu hộp thoại báo lỗi thì phải tạo configuration và đổi sang `config_id`.

## 1. Tạo app

Đã làm 5/12/2026: App ID `1011708448673657`.

Trên https://developers.facebook.com/apps bằng tài khoản Facebook của chủ dự án:

1. **Create app**: tên `PostIn.one`, email liên hệ là email công việc.
2. Use case: **Manage everything on your Page**.
3. Business portfolio: chưa gắn (chưa làm Business Verification).
4. Use cases → Customize: thêm `pages_read_engagement` và `pages_manage_posts`; bỏ `pages_manage_engagement` (không dùng). `business_management`, `pages_show_list`, `public_profile` do use case tự thêm.
5. Facebook Login for Business → Settings → **Valid OAuth Redirect URIs**: `https://postin.one/api/oauth/callback/facebook`.
6. App settings → Basic:

| Mục | Điền |
|---|---|
| App domains | `postin.one` |
| Privacy Policy URL | `https://postin.one/privacy` |
| Terms of Service URL | `https://postin.one/terms` |
| User data deletion | Instructions URL: `https://postin.one/privacy` (mục Facebook data) |
| App icon | `docs/brand/icon-1024-transparent.png` (Meta từ chối icon nền trắng; không có logo Meta) |
| Category | Business and pages |

Để app ở chế độ **Development**. Thêm tài khoản Facebook khác (nếu cần) ở App roles → Roles → Testers.

## 2. Nhập key lên VPS

Không dán secret vào chat.

```bash
ssh -i ~/.ssh/postinone_ed25519 ubuntu@15.235.255.46
sudo -i
cd /opt/postin-one/deploy
grep -q '^FACEBOOK_APP_ID=' .env || printf 'FACEBOOK_APP_ID=\nFACEBOOK_APP_SECRET=\n' >> .env
read -rp  'FACEBOOK_APP_ID: ' id
read -rsp 'FACEBOOK_APP_SECRET (dán 1 lần rồi Enter): ' secret; echo
if [[ "$id" =~ ^[0-9]{10,20}$ && "$secret" =~ ^[0-9a-f]{32}$ ]]; then
  sed -i "s|^FACEBOOK_APP_ID=.*|FACEBOOK_APP_ID=$id|; s|^FACEBOOK_APP_SECRET=.*|FACEBOOK_APP_SECRET=$secret|" .env && echo "Đã ghi" && ./up.sh
else
  echo "Sai định dạng, chưa ghi"
fi
unset id secret
```

## 3. Thử thật: checklist

Dùng một Page của chủ dự án. Video đăng thử là **công khai** trên Page.

1. [ ] Kết nối: hộp thoại Meta hiện PostIn.one và 3 quyền, chọn Page. Quay về `/app/channels`, Page hiện tên, ảnh.
2. [ ] Từ chối một quyền: báo "Allow every requested Facebook permission", không tạo kênh.
3. [ ] Đăng ngay video ngắn có tiêu đề và mô tả: trạng thái sang Published, bài có trên Page đúng tiêu đề, mô tả.
4. [ ] Hẹn giờ vài phút sau: đăng đúng giờ.
5. [ ] Video lớn (trên 100 MB): upload nhiều phần, đăng được.
6. [ ] Khởi động lại app khi đang upload: không tạo hai video.
7. [ ] Disconnect: kênh biến mất. Sau đó gỡ PostIn.one ở Facebook → Settings → Business Integrations.
8. [ ] Gỡ app trong Facebook khi kênh còn kết nối: lần kiểm tra kế tiếp gỡ kênh (mã 190/458).
9. [ ] Lưu nháp: bài thành "Đã lưu nháp", không hiện công khai trên Page, có trong Meta Business Suite để đăng sau.
10. [ ] Ghi lại trạng thái `status` thật Meta trả về (để đối chiếu `Status()` trong code).

## 4. App Review và Business Verification (hoãn)

Chỉ làm khi có giấy tờ doanh nghiệp khớp người vận hành ghi trong Privacy và Terms. Cần:

- Business Verification: tên pháp lý, địa chỉ, số điện thoại khớp từng chữ với giấy đăng ký; xác nhận qua email, điện thoại hoặc domain.
- App Review cho từng quyền: video 1080p có phụ đề, không tiếng; hướng dẫn truy cập (Meta tự dùng tài khoản thử); câu hỏi xử lý dữ liệu; ít nhất một lần gọi API thành công trong 30 ngày. Meta ghi thường có kết quả trong khoảng 1 tuần.

Mẫu giải thích quyền:

> PostIn.one (https://postin.one) lets creators upload a video once and schedule it to Facebook Pages they manage.
> - pages_show_list: after login we list the Pages the person manages so they choose which ones to connect.
> - pages_read_engagement: we read the connected Page's name and picture to show which Page a post goes to.
> - pages_manage_posts: at the time the person chose, we upload their video to the Page with the title and description they wrote. We do not edit or delete existing posts.

## Đã đáp ứng trong code

- Chỉ giữ Page token, không giữ user token.
- Disconnect xoá token ngay. Meta không cho thu hồi quyền cho riêng một Page, nên Privacy hướng dẫn gỡ app trong Facebook.
- Logo Facebook trên Lịch đăng là bản Secondary chính thức trên nền xanh `#0866FF`, không chỉnh sửa.

## Nguồn

- https://developers.facebook.com/docs/graph-api/changelog
- https://developers.facebook.com/docs/video-api/overview
- https://developers.facebook.com/documentation/video-api/guides/publishing
- https://developers.facebook.com/docs/graph-api/reference/page/videos/
- https://developers.facebook.com/documentation/video-api/reference/error-codes
- https://developers.facebook.com/docs/video-api/guides/reels-publishing
- https://developers.facebook.com/docs/permissions
- https://developers.facebook.com/docs/facebook-login/guides/access-tokens/get-long-lived/
- https://developers.facebook.com/documentation/development/create-an-app/
- https://developers.facebook.com/docs/facebook-login/facebook-login-for-business/
- https://developers.facebook.com/docs/graph-api/overview/access-levels/
- https://developers.facebook.com/docs/app-review/submission-guide
- https://developers.facebook.com/docs/development/release/business-verification
- https://developers.facebook.com/docs/development/create-an-app/app-dashboard/data-deletion-callback
- https://www.meta.com/brand/resources/facebook/logo/
