# Bàn giao

Cập nhật 12/12/2026. Nhánh `main`, remote `origin` = https://github.com/orguku/postin-one (public, tạo bằng `gh` của tài khoản `orguku`).

**Trạng thái xét duyệt (kiểm tra 8/12/2026 trên trang quản lý từng nền tảng):**
- TikTok: vẫn "In review" từ 28/11/2026, trang app báo có thể chậm vì nhiều đơn. Mục Review comments chưa có nhận xét nào.
- Google (YouTube): **đã duyệt 9/12/2026**, cả Branding và Data access (`youtube.readonly`, `youtube.upload`). Người dùng thật không còn thấy màn "unverified app" và không còn giới hạn 100 người.
- **Đã trả lời Google 8/12/2026:** thư "[Action Needed] Your Google APIs Verification Request" (checklist tự động, không nêu lỗi cụ thể) đến email công việc 03:29 ngày 8/12/2026; chủ dự án báo đã gửi trả lời cùng ngày, kèm một tài khoản thử trên postin.one (thông tin đăng nhập nằm trong thư đã gửi, không ghi vào repo): Google đã duyệt 9/12/2026 nên tài khoản thử có thể xoá nếu chủ dự án muốn. Privacy đã thêm mục "How we protect data" và đoạn chia sẻ dữ liệu Google (commit `221b24b`, đã deploy).
- Meta (Facebook): chưa nộp App Review (đang hoãn), app "Chưa đăng", không có cảnh báo hay việc cần làm.

**SEO (kiểm tra Search Console 8/12/2026):** dữ liệu 2–5/12: 113 lượt hiển thị, 1 lượt nhấp, vị trí trung bình 8,1, chủ yếu do từ "postin" (68 lượt). 5 URL được lập chỉ mục (`/`, `/terms`, `/privacy`, `/register` và bản `http://` của trang chủ), 2 URL không lập chỉ mục vì chuyển hướng. Không có hình phạt hay vấn đề bảo mật, chưa đủ dữ liệu Core Web Vitals, chưa có sitemap lúc kiểm tra. Sitemap `https://postin.one/sitemap.xml` đã gửi 8/12/2026: Google đọc thành công, thấy 5 trang.
- **Đợt 1 (8/12/2026):** `internal/app/web.go` gửi title, description, canonical và Open Graph riêng cho từng trang công khai, tạo `/robots.txt` và `/sitemap.xml` theo `BASE_URL`, trả 404 cho đường dẫn không tồn tại, `X-Robots-Tag: noindex` cho `/app`, `/forgot`, `/reset`, `/verify`. Thêm trang công khai mới thì thêm vào `publicPages` trong file đó và `titles` trong `web/src/app.tsx`. Ảnh chia sẻ: `web/public/og.png` (1200×630).
- **Đợt 2 (chờ TikTok và Google duyệt xong):** thêm trang nội dung theo từ khoá, URL riêng cho tiếng Việt, HTML có sẵn nội dung (hiện do JavaScript dựng).

**Đang chạy:** https://postin.one trên VPS OVH, deploy lần cuối 12/12/2026 (commit đang chạy: link mã nguồn ở chân trang), chứng chỉ Let's Encrypt qua Caddy. Lịch sử public bắt đầu từ một commit gốc mới, tác giả `Nguyễn Hồng Việt <hongviet.congviec@gmail.com>` (chủ dự án chọn để không lộ email icloud). Lịch sử cũ chỉ còn ở nhánh local `history-private`: **không push nhánh này**. Repo này đặt `user.email` local là email công việc.

**Email đã thử thật (27/11/2026):** đăng ký trên https://postin.one, thư xác minh đến Gmail, xác minh được, Gmail báo SPF, DKIM, DMARC đều PASS. **Việc còn treo:** API key Resend đang dùng từng bị dán vào chat; chủ dự án cần tạo key mới, revoke key cũ, nhập lại bằng lệnh `read -rsp` trong `docs/DEPLOY.md`, rồi `docker compose up -d --force-recreate app`.

**Sao lưu (28/11/2026):** R2 bucket `postinone-backup` (private, vùng Asia Pacific, Standard) trong tài khoản Cloudflare của chủ dự án; token R2 chỉ quyền Object Read & Write cho bucket đó, chủ dự án tự nhập. `deploy/backup.env` trên VPS có `AWS_DEFAULT_REGION=auto`. Lần đầu (snapshot `e5fcb7cb`, có video thử) đã khôi phục thử ra thư mục tạm: dump đọc được, video khớp SHA-256. Từ 28/11/2026 chủ dự án chọn **chỉ sao lưu database**: đã deploy `f2a7aa2`, chủ dự án đồng ý xoá `e5fcb7cb` (đã `forget` + `prune`), snapshot hiện tại `f7542d9d` chỉ có `/backup/db/postinone.dump`, `restic check` không lỗi. Cron `/etc/cron.d/postinone-backup` chạy 20:30 UTC (3:30 giờ VN), log `/var/log/postinone-backup.log`. Chưa có cảnh báo tự động khi sao lưu lỗi. Chưa thử `restore.sh` trên VPS thật (đã thử ở local).

**TikTok (27/11/2026):** app mới **PostIn.one**, App ID `7712761835493230610`, thuộc tổ chức "Nguyen Hong Viet" (app POST BAI của ttup để nguyên). Domain `postin.one` đã verify bằng TXT ở `@` trên Cloudflare (`tiktok-developers-site-verification=...`): **không xoá bản ghi này**. Sandbox `postin-one-sandbox` đã lưu: icon `docs/brand/icon-1024.png`, Productivity, Terms/Privacy/Web URL trên postin.one, Login Kit (redirect `https://postin.one/api/oauth/callback/tiktok`), Content Posting API bật Direct Post, scope `user.info.basic`, `video.publish`, `video.upload`. **Đã nộp duyệt 28/11/2026** (bản Production nhập từ Sandbox, 3 video demo, phần giải thích 986/1000 ký tự như `docs/TIKTOK.md` mục 5, lý do nộp "First submission: Login Kit and Content Posting API (Direct Post and inbox upload) for our web app postin.one."). Đang chờ TikTok trả lời qua email; trang app có nút Recall nếu cần rút lại. Sau khi duyệt app còn bước audit Content Posting API. Target user đã thêm, key Sandbox (`sb...`) đã nhập trên VPS.

**Thử thật với TikTok Sandbox (27/11/2026, tài khoản riêng tư):**
- Kết nối kênh qua Login Kit: đạt (kênh hiện tên và ảnh).
- Đăng thẳng `SELF_ONLY`: đạt, TikTok trả `PUBLISH_COMPLETE` sau khoảng 18 giây, chủ dự án thấy bài riêng tư trên tài khoản.
- Gửi inbox: đạt. TikTok trả `SEND_TO_USER_INBOX` sau khoảng 18 giây, nhưng thông báo trong app TikTok đến **sau khoảng 6 giờ**. Form soạn bài đã có ghi chú việc này (commit sau `55bd740`).
- Hẹn giờ (bước 4): đạt, bài hẹn 23:48:00 (giờ VN) được gửi lúc 23:48:04 và `published` lúc 23:48:22.
- Chọn Everyone (bước 6): bài `failed` sau 5 giây với lý do TikTok `unaudited_client_can_only_post_to_private_accounts` (chỉ tiếng Anh). Cùng lỗi này cũng trả về cho bài `SELF_ONLY` khi tài khoản đang **công khai**: TikTok xét chế độ tài khoản, không chỉ quyền xem của bài.
- Video dài hơn giới hạn (bước 7): giao diện chặn ("This account accepts videos up to 3600 seconds"). Kiểm tra phía server chưa thử với TikTok thật.
- Khởi động lại giữa chừng (bước 9): (a) dừng trước khi có `publish_id`: chạy lại gọi init đúng một lần, không trùng; (b) dừng khi đang upload (`chunk 1 of 1: context canceled`, đã có `publish_id`): app chỉ hỏi trạng thái, không init lại, chủ dự án xác nhận TikTok **không có bài**. Bài #5 chờ đủ 1 giờ (`giveUpAfter`) rồi mới thành `failed`.
- Làm mới token (bước 10): ép `expires_at` còn 5 phút, mở form soạn bài, app lấy token mới, hạn mới +24 giờ.
- Ngắt kết nối (bước 8, 28/11/2026): đạt, có cảnh báo trước, bài đang chờ bị huỷ, kênh biến mất. Kênh TikTok thử hiện **đã ngắt**, cần kết nối lại trước khi thử tiếp.
- Thông báo inbox trên điện thoại: đạt, mở và đăng được từ thông báo "Video của bạn từ PostIn.one đã sẵn sàng".
- Video demo (28/11/2026): bản nộp ở `~/Videos/Screencasts/nop-duyet/` (3 file MP4 H.264 1080p, Video 2 gộp màn hình máy tính và điện thoại). Bản gốc `.webm` không tua được, đừng nộp bản gốc. Đã nộp (xem mục TikTok ở trên). Video 1 nộp bản nén lại 8,9 MB. Domain: `postin.one` (Namecheap, hết hạn 27/11/2027). DNS đã chuyển sang Cloudflare (tài khoản sẵn có của chủ dự án, gói Free), nameserver `melissa.ns.cloudflare.com`, `tim.ns.cloudflare.com`, đổi ở Namecheap 27/11/2026. Bản ghi: A `@` và A `www` → `15.235.255.46`, **DNS only**. Chuyển tiếp email của Namecheap đã ngừng.
- Resend (tài khoản sẵn có `hongviet.xyz`, vùng Tokyo): `postin.one` **đã verified**. Bản ghi trên Cloudflare: TXT `resend._domainkey`, CNAME `send` → `send.forge.rmta.net`, CNAME `rsend` → `rsend-apne1.forge.rmta.net` (DNS only), TXT `_dmarc` (xem dòng dưới). Không thêm MX nhận thư của Resend.
- Cloudflare Email Routing: đã bật cho `postin.one` (MX route1-3, SPF `include:_spf.mx.cloudflare.net` ở `@`, DKIM `cf2024-1`). Đích `hongviet.congviec@gmail.com` đã xác minh. Quy tắc `support@postin.one` và `dmarc@postin.one` chuyển về đó. DMARC đã thành `v=DMARC1; p=none; rua=mailto:dmarc@postin.one`.

**YouTube (3/12/2026):** chủ dự án chọn làm YouTube trong lúc chờ TikTok duyệt; project Google Cloud dùng email công việc. Hướng dẫn và checklist ở `docs/YOUTUBE.md`. Đã thêm logo YouTube có link về kênh (trang Kênh, form soạn bài). `web/public/youtube-icon.png` là bản `yt_icon_red_digital.png` từ gói "Core YouTube icon" của https://brand.youtube/youtube-icon/ (chủ dự án tải 3/12/2026), chỉ thu nhỏ, không đổi màu. Google Cloud (email công việc): project `postin-one`, YouTube Data API v3 bật, màn đồng ý External, **In production** từ 5/12/2026 (test user còn lưu: `hongviet.congviec`, `tiktok.chan.us.03`), client `postin-one-web` (redirect `/api/oauth/callback/youtube`), client ID và secret đã nhập trên VPS. Google xếp `youtube.upload` và `youtube.readonly` là **sensitive**: phải nộp xác minh scope trước khi mở cho người dùng thật. Logo `docs/brand/icon-120.png` đã tải lên Branding (3/12/2026). Domain `postin.one` đã xác minh trong Search Console bằng email công việc (property kiểu Domain), qua TXT `google-site-verification=...` ở `@` trên Cloudflare: **không xoá bản ghi này**, Google kiểm tra lại định kỳ. **Đã nộp xác minh Google 5/12/2026.** Thương hiệu đã xác minh và đang hiện trên màn đồng ý (tên PostIn.one, logo). **Google đã duyệt xác minh OAuth 9/12/2026** (thư "OAuth Verification Request Acknowledgement" gửi email công việc): project `postin-one` (số 821309653974) được dùng `youtube.readonly` và `youtube.upload` cho người dùng thật. Thêm scope mới hoặc sửa màn đồng ý thì phải nộp xác minh lại. Video demo: https://youtu.be/HCxFp3b3FdY (Unlisted, kênh Music Battle Up của `tiktok.chan.us.03`, **không xoá**). Phần giải thích scope theo mẫu `docs/YOUTUBE.md` mục 6; Additional info ghi cách tự thử, link mã nguồn, client duy nhất `postin-one-web`, việc thu hồi token. Questionnaire: personal / internal / testing / WordPress SMTP đều No. **Không sửa Branding và Data Access** nếu không định nộp xác minh lại. Từ 5/12/2026 YouTube luôn hỏi chọn tài khoản (`prompt=select_account consent`), để `client_id` hiện gần đầu link trên màn "Choose an account".

**Facebook Page (5/12/2026):** chủ dự án chọn **chưa làm Business Verification** (hộ kinh doanh hiện có đứng tên người khác, ngành tạp hóa): app Meta để chế độ Development, chỉ Page của người có vai trò trong app kết nối được. Hướng dẫn, checklist, mẫu App Review ở `docs/FACEBOOK.md`. Upload chuyển sang host `graph.facebook.com` (Meta ngừng khuyến nghị `graph-video.facebook.com`). App Meta `PostIn.one` (App ID `1011708448673657`) tạo 5/12/2026 bằng tài khoản Facebook của chủ dự án, email liên hệ là email công việc, chưa gắn business portfolio. Đã cài: use case "Quản lý mọi thứ trên Trang" với `pages_show_list`, `pages_read_engagement`, `pages_manage_posts` (cùng `business_management`, `public_profile` do use case tự thêm); redirect URI; miền `postin.one`; Privacy, Terms, link hướng dẫn xoá dữ liệu; icon nền trong suốt; hạng mục Doanh nghiệp và Trang. Key đã nhập lên VPS 5/12/2026.

**Thử thật Facebook (5/12/2026):**
- Bước 1 kết nối: đạt. Gửi `scope` vẫn dùng được, không cần `config_id`. Chủ dự án chọn 4 Page (Ma Ở Nhà, Ma Sợ Người, Làm Lãnh Đạo, MlemStick - AI Sticker Maker), đều có tên, ảnh; token Page lưu hạn năm 2076 (không hết hạn theo thời gian).
- Bước 3 đăng ngay: đạt. Bài #27 lên Page Ma Sợ Người sau 18 giây, chế độ Công khai. Video dọc tải qua `/me/videos` tự hiện trong tab Reels của Page.
- Chưa xác nhận người không có vai trò trong app có thấy bài không (app đang ở Development).
- Đã thử rồi gỡ ô "Lưu nháp" (`published=false`, commit 8886441, gỡ cùng ngày): Meta nhận video ở chế độ chưa đăng, nhưng video không hiện ở Page, ở các tab Bản nháp, Đã lên lịch, Clip của Business Suite, cũng không có trong `/me/videos` hay `/me/video_reels`. Đó là video ẩn (dùng cho quảng cáo), không phải bản nháp; API không tạo được bản nháp của Business Suite. Video thử #28 ("TEST POST 002", Page Ma Sợ Người) còn ẩn, không ai thấy; không xoá được vì không biết ID.

**Lịch đăng (5/12/2026, đã deploy):** lọc theo nền tảng (All / TikTok / YouTube / Facebook, lưu ở `?platform=`), nhãn nền tảng trên mỗi bài, bài YouTube hiện tiêu đề. Bài đã mất video hiện logo nền tảng trên màu thương hiệu. File logo chính thức, chỉ thu nhỏ: `web/public/brand/tiktok.png` (`TikTok_Icon_Black_Circle` từ Logo Pack ở developers.tiktok.com/doc/getting-started-design-guidelines) và `web/public/brand/facebook.png` (`Facebook_Logo_Secondary` từ meta.com/brand/resources/facebook/logo, bản dành cho nền xanh `#0866FF`, chừa khoảng trống bằng nửa chiều rộng logo). Chủ dự án tải hai gói này 5/12/2026.

**Thử thật YouTube (3/12/2026, kênh Spunki Battle):**
- Bước 1 kết nối, 2 Private, 3 Unlisted + made for kids, 4 nhãn AI, 5 hẹn giờ (12:20:00 → đăng 12:20:21), 6 làm mới token: đạt, chủ dự án xác nhận trong YouTube Studio.
- Bước 7: khởi động lại app khi đang upload (bài #22, `context canceled`), app thử lại sau 2 phút, Studio có đúng một video.
- Bước 8 Disconnect: đạt. Kênh gỡ khỏi PostIn.one, log không lỗi, chủ dự án xác nhận PostIn.one không còn trong https://myaccount.google.com/connections của tài khoản kênh.
- Bước 9 thu hồi từ phía Google: đạt. Ngay sau khi thu hồi, access token cũ bị Google trả `401`, app coi là lỗi chưa chắc và hẹn kiểm tra lại sau 1 ngày. Lần kiểm tra sau phải làm mới token, nhận `invalid_grant` và gỡ kênh (thử bằng cách cho `checked_at` cũ và `expires_at = now()`). Kênh bị gỡ trong khoảng 1 ngày, trong hạn 30 ngày của chính sách.
- Chưa thử: bước 10 (tài khoản không có kênh).
- Video 16 giây quay dọc được YouTube xếp vào Shorts.

## Đã xong

- Backend Go: tài khoản, xác minh email, quên mật khẩu, email báo bài lỗi (SMTP), giới hạn chống lạm dụng, media MP4 (250 MB, 2 GB mỗi người, tự xoá 24 giờ sau khi đăng, 3 ngày sau khi bài lỗi hoặc bị huỷ), hàng đợi đăng bài chống đăng trùng.
- Nền tảng: TikTok, Facebook Page, YouTube. Mỗi người kết nối được nhiều kênh trên cùng nền tảng (khoá `user_id, platform, account_id`); nền tảng dùng tài khoản đang đăng nhập trên trình duyệt.
- **Link kết nối chia sẻ (12/12/2026, commit `646ecd9`, đã deploy):** trang Kênh có nút tạo link `https://postin.one/connect#<mã>` cho từng nền tảng, tự chép vào clipboard. Ai mở link cũng kết nối được tài khoản của họ vào PostIn.one của người tạo link, không cần đăng nhập; trang `/connect` hiện email người tạo link trước khi chuyển sang nền tảng. Link dùng một lần, hạn 24 giờ (`shareLife` trong `internal/app/channels.go`), cột `oauth_states.shared`. Callback OAuth không còn bắt buộc phiên đăng nhập: mã thường (nút Kết nối, 10 phút) vẫn chỉ dùng được bởi chính người tạo. TikTok thêm `disable_auto_auth=1` để luôn hiện màn cấp quyền. Chưa thử với nền tảng thật.
- Web React: dòng thời gian, tuần, tháng; soạn một video cho nhiều kênh; thư viện video; kênh; tài khoản; trang giới thiệu, Privacy, Terms; tiếng Anh và tiếng Việt.
- Giao diện: phong cách "ấm và tối giản" chủ dự án đã chọn.
- Phiên đăng nhập: cookie 30 ngày. Khi phiên còn hạn, `/login` và `/register` tự chuyển vào `/app`, header trang công khai hiện "Mở ứng dụng".
- Dòng thời gian mẫu ở trang chủ dùng 3 ảnh CC0 của StockSnap, lưu ở `web/public/sample/` (không tải từ trang khác).
- Logo: chữ P bo tròn với chấm cam (mẫu C, chủ dự án chọn 28/11/2026). `web/public/logo.svg` dùng cho logo và favicon; icon 1024×1024 cho TikTok ở `docs/brand/icon-1024.png` (đã thay trong Sandbox). Trang so sánh các mẫu: https://claude.ai/artifact/6VP4kYHLVVeAvWFGSzAG4D (riêng tư).
- Gói deploy: `Dockerfile`, `deploy/` (Compose, Caddy HTTPS, PostgreSQL 17, sao lưu database bằng restic, giữ 14 ngày, không sao lưu video). Privacy đã thêm đoạn sao lưu. Hướng dẫn: `docs/DEPLOY.md`, TikTok: `docs/TIKTOK.md`. Đã thử trên máy local: build, chạy, sao lưu vào kho local, xoá dữ liệu rồi khôi phục được database và video.

`make test` đạt ở commit trên.

## Chưa kiểm chứng

- **Chưa thử với bất kỳ nền tảng thật nào**, và chưa thử với nhà cung cấp email thật. Mọi thử nghiệm dùng server giả.
- Chưa thử chạy theo README trên máy sạch.
- Gói deploy chưa chạy trên VPS thật, chưa thử Let's Encrypt, Cloudflare, Resend, R2.
- Các giả định cần thử trên nền tảng thật nằm trong README, mục "Facebook và YouTube" và "Hạn chế đã biết". Rủi ro lớn nhất: luồng upload theo phần của Facebook Page.

## Chưa làm

- Cảnh báo tự động khi sao lưu lỗi (hiện phải xem log hằng tuần).
- Đăng ảnh, R2, CAPTCHA, thông báo lỗi server bằng tiếng Việt.
- Lệnh gửi thư thử (đã đề xuất, chưa làm).

`YEU-CAU.md` mục 3 còn ghi River và R2. Thực tế dùng bảng `posts` làm hàng đợi và lưu file trên ổ đĩa, xem `docs/THIET-KE.md`.

## Quyết định của chủ dự án

- Viết bằng Go, được dựa vào Postiz, công khai mã nguồn theo AGPL-3.0.
- Giữ bắt buộc xác minh email.
- Giao phó quyền quyết định kỹ thuật, chủ dự án nghiệm thu cuối. Quyền này không gồm: mua dịch vụ, tạo tài khoản, nhập secret, push, deploy, gửi hồ sơ xét duyệt.
- Domain `postin.one` (chủ dự án xác nhận 27/11/2026).
- VPS: OVHcloud, đã mua 27/11/2026. Tên `vps-aa9d8a86.vps.ovh.ca`, IPv4 `15.235.255.46`, IPv6 `2402:1f00:8000:800::5267`. VPS-2 (4 vCore, 8 GB, 75 GB), Singapore, gia hạn tháng không cam kết (kỳ sau 27/12/2026).
  - Đã cài lại Ubuntu 24.04 với key `~/.ssh/postinone_ed25519` (trên máy chủ dự án, không passphrase): `ssh -i ~/.ssh/postinone_ed25519 ubuntu@15.235.255.46`. `sudo` không hỏi mật khẩu (mặc định OVH).
  - Đã chạy `deploy/setup-server.sh`: cập nhật, `ufw` chỉ mở 22/80/443, tắt SSH bằng mật khẩu, Docker và Compose. Chưa clone code, chưa chạy app.
  - Trang quản lý cũ (manager) bị màn nhắc 2FA che; dùng Console mới: https://console.ca.ovhcloud.com/#/bare-metal/vps. Chủ dự án nên bật 2FA.
- Repo public: chủ dự án chưa tạo. Thiếu nó thì site HTTPS không khởi động (`SOURCE_URL`). Trước khi push phải hỏi lại: push nguyên lịch sử hay tạo lịch sử mới.
- Đã chốt 27/11/2026: DNS chuyển sang Cloudflare (proxy **tắt**, vì gói Free chặn request trên 100 MB), gửi mail bằng Resend. Theo đó: nhận mail bằng Cloudflare Email Routing, sao lưu lên R2.

Nút sao chép cài đặt giữa các kênh cố ý không chép quyền xem, quyền tương tác và ô đồng ý, theo guideline TikTok. Đừng nới ra khi chưa đối chiếu lại guideline.

## Việc chủ dự án còn phải làm

Theo thứ tự trong `docs/DEPLOY.md` rồi `docs/TIKTOK.md`:

1. VPS.
2. Cloudflare (DNS, Email Routing, R2) và Resend.
3. App và key trên TikTok (Sandbox), Meta, Google Cloud. Redirect URI: `https://postin.one/api/oauth/callback/<tiktok|facebook|youtube>`.
4. Repo public để đặt `SOURCE_URL`. **Trước khi push:** `YEU-CAU.md` và trang pháp lý có tên và email chủ dự án, `YEU-CAU.md` đã nằm trong lịch sử commit.
5. Đọc lại Privacy và Terms, nhờ người có chuyên môn pháp lý xem.

## Quy tắc TikTok cần nhớ

TikTok từ chối app dùng riêng hoặc nội bộ. Cần website hoàn chỉnh, domain đã verify, video demo quay trên Sandbox khớp domain đã khai. Khi chưa qua audit, bài chỉ ở chế độ riêng tư. Chi tiết ở `YEU-CAU.md` mục 7.

## Môi trường trên máy hiện tại

- Go 1.27 tại `/snap/bin` (thêm vào `PATH`). Node 22.23.4 qua `nvm use 22.23.4`; shell mặc định có thể trỏ Node cũ.
- `make db` chạy container `postinone-db`, cổng 5460. `make test` dùng database `postinone_test` và **xoá dữ liệu trong đó**.
- Có thể còn một server demo (nền tảng giả) ở cổng 8090, tự tắt sau tối đa 4 giờ kể từ lúc bật. Nó là binary test tạm, không nằm trong repo, dùng database `postinone_demo`.
- Máy có container của project khác. Không đụng vào.
- `docs/giao-dien/` là 4 mẫu giao diện tĩnh, chưa commit, không phải code app.
- Thử gói deploy ở local: đặt `COMPOSE_PROJECT_NAME=postinonetest` và một `deploy/compose.override.yml` đổi cổng Caddy, để không đụng cổng 80/443. `.env`, `backup.env`, `compose.override.yml` trong `deploy/` bị gitignore.
- `.claude/settings.json` trong thư mục này còn chặn đọc repo `postiz-app`, tạo từ quyết định cũ. Chủ dự án tự xoá nếu cần đọc repo đó.
- Bản fork Postiz đã rebrand nằm ở `../postiz-app`, nhánh `feat/postinone-rebrand`, chỉ để tham khảo, không deploy.
