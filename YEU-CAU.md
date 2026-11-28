# PostIn.one: bản yêu cầu sản phẩm

Ngày soạn: 27/11/2026. Trạng thái: bản nháp, chủ dự án cần đọc lại.

## 1. Ràng buộc bắt buộc

Chủ dự án đổi quyết định ngày 27/11/2026: **được dựa vào Postiz** và **công khai mã nguồn**. Mục này thay thế các ràng buộc "giữ kín" và "viết độc lập" trước đó, kể cả tiêu chí chỉ cấm GPL hoặc AGPL.

- Giấy phép: **AGPL-3.0**. Giữ file `LICENSE`, ghi rõ dự án dựa trên Postiz (https://github.com/gitroomhq/postiz-app).
- Người dùng web phải lấy được source của đúng bản đang chạy.
- Không dùng tên hoặc logo Postiz làm thương hiệu.
- Thư viện thêm vào phải có giấy phép tương thích AGPL-3.0.
- Không đưa secret vào repo hoặc vào chat.

## 2. Sản phẩm

PostIn.one là dịch vụ web cho phép người sáng tạo nội dung và doanh nghiệp soạn, xem trước và lên lịch đăng bài lên tài khoản mạng xã hội mà họ kết nối.

- Công khai: ai cũng đăng ký được.
- Miễn phí lúc đầu, chưa làm thanh toán.
- Mục tiêu gần nhất: được TikTok duyệt để đăng bài qua API.
- TikTok từ chối công cụ chỉ dùng cá nhân hoặc nội bộ.
- Người vận hành: Nguyễn Hồng Việt. Email liên hệ công khai: hongviet.congviec@gmail.com.
- Domain: postin.one, đã mua trên Namecheap ngày 27/11/2026. Chưa kiểm tra tên có trùng thương hiệu hay không.

## 3. Công nghệ đã chọn

- Backend: Go. Một ứng dụng gồm API và worker chạy nền.
- Dữ liệu và hàng đợi job: PostgreSQL, thư viện River. Cần kiểm tra giấy phép và bản hiện hành.
- Lưu media: Cloudflare R2. Trình duyệt tải file thẳng lên R2. Xem lại giá hiện tại.
- Frontend: React và Vite, thiết kế giao diện và logo mới.
- Mỗi nền tảng đăng bài nằm sau một interface chung. Logic chung không chứa nhánh riêng cho một nền tảng.

## 4. Phạm vi giai đoạn 1

Thứ tự nền tảng: **TikTok**, sau đó Facebook Page, sau đó YouTube.

### Tính năng

- Đăng ký, đăng nhập, đăng xuất, quên mật khẩu, xoá tài khoản.
- Kết nối, kết nối lại và ngắt kết nối kênh.
- Soạn bài với video hoặc ảnh, xem trước, đăng ngay hoặc lên lịch.
- Calendar theo tuần và tháng. Sửa và huỷ bài đang chờ.
- Trạng thái từng bài: nháp, chờ, đang đăng, đã đăng, lỗi. Hiện lý do lỗi.
- Thư viện media.
- Email khi đăng lỗi, nút đăng lại.
- Giao diện tiếng Việt và tiếng Anh, dùng được trên điện thoại.

### Để sau

Analytics, team, thanh toán.

### Không làm

Các nền tảng khác, tính năng AI, extension trình duyệt, public API, webhooks, affiliate.

## 5. Yêu cầu độ tin cậy và an toàn

- **Không đăng trùng.** Khi worker khởi động lại, hết thời gian chờ hoặc không rõ kết quả, phải kiểm tra trạng thái trước khi gửi lại.
- Lỗi tạm thời được thử lại có giãn cách. Lỗi vĩnh viễn dừng lại và báo người dùng.
- Mỗi người chỉ truy cập được dữ liệu của mình.
- Mật khẩu được hash bằng thuật toán dành cho mật khẩu.
- Token của nền tảng được **mã hoá** khi lưu. Tự làm mới khi gần hết hạn.
- **Ngắt kết nối thì xoá token ngay.** Thu hồi quyền phía nền tảng nếu API hỗ trợ. Huỷ các bài đang chờ của kênh đó và báo trước cho người dùng.
- Xoá tài khoản thì xoá dữ liệu cá nhân, token và file. Nếu phải giữ lại gì, ghi rõ trong Privacy.
- Giới hạn tần suất cho đăng ký, đăng nhập và upload. Có biện pháp chặn đăng ký ảo.
- Không ghi token hoặc mật khẩu vào log.

## 6. Dung lượng

Các con số dưới đây là đề xuất, chủ dự án chốt ở bước thiết kế.

- Video tối đa 200–300 MB. Ảnh tối đa 10 MB.
- Hạn mức mỗi người khoảng 2 GB.
- Tự xoá video sau khi đăng N ngày. Không xoá file còn dùng cho bài đang chờ hoặc bài khác. Ghi quy tắc này vào Privacy và Terms.

## 7. TikTok

Nguồn đã đọc ngày 27/11/2026. Phải đọc lại bản hiện hành khi thiết kế:

- https://developers.tiktok.com/doc/app-review-guidelines
- https://developers.tiktok.com/doc/content-sharing-guidelines
- https://developers.tiktok.com/doc/content-posting-api-get-started
- https://developers.tiktok.com/doc/content-posting-api-media-transfer-guide
- https://developers.tiktok.com/doc/getting-started-create-an-app

Cần đọc thêm: Login Kit, Sandbox, danh sách Scopes, form audit.

Scope đề xuất cho giai đoạn 1 (không làm analytics): `user.info.basic`, `video.publish`, `video.upload`. Chỉ xin scope thật sự dùng, và mọi scope phải xuất hiện trong video demo.

### Màn hình đăng bài

- Hiện nickname tài khoản, lấy thông tin creator mới nhất trước khi hiện form.
- Nếu tài khoản tạm thời không đăng được thì chặn và báo người dùng.
- Kiểm tra độ dài video theo giới hạn của tài khoản.
- Có preview. Người dùng sửa được title và hashtag.
- Privacy chọn từ dropdown theo danh sách TikTok trả về, không có giá trị mặc định.
- Comment, Duet, Stitch không tick sẵn. Mục bị tài khoản tắt thì làm mờ. Bài ảnh chỉ có Comment.
- Công tắc nội dung thương mại mặc định tắt. Bật thì hiện "Your brand" và "Branded content". Chưa chọn mục nào thì khoá nút đăng.
- Branded content không được để private.
- Trước nút đăng có câu đồng ý Music Usage Confirmation. Nội dung đổi khi chọn Branded content, theo guideline.
- Không chèn watermark hoặc logo quảng bá vào nội dung.
- Chỉ gửi file sau khi người dùng đồng ý. Báo việc xử lý có thể mất vài phút và theo dõi trạng thái.
- Server cũng phải kiểm tra các quy tắc trên, không chỉ giao diện.
- Với bài lên lịch, người dùng chọn và đồng ý ngay lúc lên lịch. Thiết kế cần quy định cách xử lý khi tuỳ chọn của tài khoản đã đổi trước giờ đăng.

### Trước và sau khi duyệt

- Khi chưa qua audit: bài chỉ ở chế độ `SELF_ONLY`, tối đa 5 người dùng đăng trong 24 giờ, tài khoản phải để private lúc đăng.
- URL ảnh gửi kiểu `PULL_FROM_URL` phải thuộc domain đã verify, dùng HTTPS và không redirect. Nếu dùng R2, gắn domain riêng, ví dụ `media.postin.one`.
- App chưa từng được duyệt phải quay video demo trên Sandbox.

## 8. Facebook Page và YouTube

Chưa nghiên cứu. Trước khi thiết kế, đọc tài liệu chính thức về quyền cần xin, quy trình xét duyệt (Meta App Review, Google OAuth verification, YouTube API audit), hạn mức API và yêu cầu về Privacy.

## 9. Website công khai

- Phải là website hoàn chỉnh, không chỉ là landing page hoặc trang đăng nhập: giới thiệu, tính năng, cách dùng, giá, liên hệ.
- Link Terms và Privacy thấy ngay ở trang chủ, không nằm trong menu.
- Domain trong video demo khớp Web URL đã khai với TikTok.
- Privacy và Terms **viết mới theo đúng hành vi của hệ thống mới**: dữ liệu thu thập, dữ liệu TikTok theo từng scope, bên nhận dữ liệu, cookie, thời gian lưu, cách xoá. Mỗi câu phải đối chiếu được với code.
- Chủ dự án chốt độ tuổi tối thiểu và luật áp dụng. Nên nhờ người có chuyên môn pháp lý đọc.

## 10. Quyết định đã chốt

Chủ dự án trao quyền quyết định ngày 27/11/2026 và sẽ nghiệm thu cuối. Mục này **thay thế** chữ "đề xuất" ở mục 6 và yêu cầu chờ duyệt thiết kế ở mục 1: vẫn viết tài liệu thiết kế trước, nhưng không dừng chờ duyệt.

| Việc | Quyết định |
|---|---|
| Video tối đa | 250 MB |
| Hạn mức mỗi người | 2 GB |
| Tự xoá video | Khi mọi bài dùng video đã xong: 48 giờ sau khi đăng hoặc gửi thành công, 3 ngày sau khi bài lỗi hoặc bị huỷ. Bài đang chờ giữ video. Chủ dự án đổi ngày 28/11/2026 (trước đó: 7 ngày, bài lỗi giữ đến khi người dùng xoá) |
| Độ tuổi tối thiểu | 18 |
| Mục tiêu tải ban đầu (giả định) | 500 người dùng, 1.000 video mỗi ngày. Phải có cách đo |
| Máy chủ (giả định) | Một VPS 2 vCPU, 4 GB RAM, PostgreSQL cùng máy, có sao lưu ra ngoài máy |
| Email | SMTP chuẩn, chọn nhà cung cấp lúc deploy |
| Luật áp dụng | Bản nháp ghi pháp luật Việt Nam, **chờ luật sư xác nhận** |

Các số giả định phải đổi được bằng cấu hình.

Quyền quyết định **không** gồm: mua domain hoặc dịch vụ, tạo tài khoản, nhập secret, push lên repo từ xa, deploy ra ngoài, gửi hồ sơ xét duyệt. Những việc này phải hỏi chủ dự án.

## 11. Thứ tự làm

1. Tài liệu thiết kế.
2. Nền: đăng ký, đăng nhập, database, hàng đợi, upload.
3. TikTok trọn luồng, có test cho việc không đăng trùng và các quy tắc ở mục 7.
4. Website công khai, Privacy, Terms.
5. Facebook Page, rồi YouTube.

Mỗi bước phải chạy được và test đạt trước khi sang bước sau. Dùng tên database, cổng và container riêng. Không đụng project khác trên máy. Khi chưa có key thật, test với server giả lập và **ghi rõ là chưa thử với nền tảng thật**.

## 12. Tiêu chí nghiệm thu

1. [ ] Chạy được toàn bộ ở local theo README, bắt đầu từ máy chưa cài gì cho project.
2. [ ] Đăng ký, đăng nhập, quên mật khẩu, xoá tài khoản hoạt động.
3. [ ] Upload video, lên lịch, sửa, huỷ trên calendar.
4. [ ] Đủ các quy tắc màn đăng TikTok ở mục 7, cả giao diện lẫn server.
5. [ ] Có test chứng minh khởi động lại worker giữa chừng không đăng trùng.
6. [ ] Ngắt kết nối kênh thì token bị xoá. Kiểm tra được trong database.
7. [ ] Token trong database ở dạng đã mã hoá.
8. [ ] File quá 250 MB hoặc vượt hạn mức bị từ chối.
9. [ ] Trang giới thiệu, Privacy, Terms hiển thị đúng trên máy tính và điện thoại.
10. [ ] Giao diện có tiếng Việt và tiếng Anh.
11. [ ] Có danh sách giấy phép thư viện, tất cả tương thích AGPL-3.0.
12. [ ] Báo cáo cuối liệt kê rõ phần đã thử, chưa thử và còn thiếu.
