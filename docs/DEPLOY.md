# Đưa PostIn.one lên postin.one

Tài liệu này hướng dẫn từng bước. Chủ dự án làm mọi việc liên quan đến tài khoản, thanh toán và secret. Mọi secret được tạo hoặc gõ thẳng trên máy chủ, không dán vào chat.

**Đã thử:** trên máy local đã build image, chạy cả stack (Caddy dùng HTTPS nội bộ), đăng ký tài khoản, sao lưu vào kho restic local, xoá dữ liệu rồi khôi phục được database. (Bản thử đó còn sao lưu cả video; từ 28/11/2026 chỉ sao lưu database.)
**Chưa thử:** VPS thật, Let's Encrypt thật, Cloudflare, Resend, R2, TikTok.

## 0. Gói deploy gồm gì

| File | Việc |
|---|---|
| `Dockerfile` | Build web rồi build server Go thành một image |
| `deploy/compose.yml` | PostgreSQL 17, app, Caddy. Chỉ Caddy mở cổng 80 và 443. Log của container tự xoay vòng |
| `deploy/Caddyfile` | HTTPS tự động bằng Let's Encrypt. `www` chuyển về tên chính. Gửi IP thật của người dùng qua `X-Real-IP` |
| `deploy/up.sh` | Build và chạy đúng commit đang checkout. Ghi commit vào `.env` để link mã nguồn trỏ đúng bản đang chạy (AGPL) |
| `deploy/backup.sh` | Mỗi ngày: dump database, sao lưu bằng restic (mã hoá trước khi gửi), giữ 14 bản. **Không sao lưu video** |
| `deploy/restore.sh` | Thay database bằng một bản sao lưu. Video trên máy giữ nguyên |
| `deploy/env.example`, `deploy/backup.env.example` | Mẫu cấu hình |

Privacy đã có đoạn nói về sao lưu: mỗi ngày, chỉ database, mã hoá, giữ 14 ngày, dữ liệu đã xoá có thể còn trong bản sao lưu tối đa khoảng 15 ngày. Đổi số ngày giữ thì phải sửa cả `backup.sh` và Privacy.

## 1. Chuẩn bị (chủ dự án quyết định)

| Việc | Đề xuất |
|---|---|
| VPS | **Đã chọn:** OVHcloud VPS-2 Singapore (4 vCPU, 8 GB, 75 GB), Ubuntu 24.04 |
| DNS | **Đã chọn:** Cloudflare (miễn phí), **proxy tắt** |
| Email gửi đi | **Đã chọn:** Resend, SMTP, gói miễn phí 3.000 thư/tháng, tối đa 100 thư/ngày |
| Email nhận | Cloudflare Email Routing chuyển `support@` và `dmarc@` về Gmail |
| Sao lưu | Cloudflare R2 (miễn phí 10 GB, sau đó 0,015 USD/GB/tháng) hoặc Backblaze B2 |
| Mã nguồn | Repo public trên GitHub |

Ghi ra trình quản lý mật khẩu, **ngoài máy chủ**: `ENCRYPTION_KEY`, `RESTIC_PASSWORD`, key R2, key Resend. Mất `RESTIC_PASSWORD` thì không ai đọc được bản sao lưu. Khôi phục với `ENCRYPTION_KEY` khác thì mọi kênh phải kết nối lại.

## 2. Dựng VPS

**Cách nhanh:** sau khi VPS có SSH key và đăng nhập được, chạy từ thư mục dự án trên máy bạn:

```bash
ssh -i ~/.ssh/postinone_ed25519 ubuntu@IP_VPS 'sudo bash -s' < deploy/setup-server.sh
```

Script làm đúng các bước 3 và 4 dưới đây, đồng thời tắt đăng nhập SSH bằng mật khẩu. Ảnh Ubuntu của OVH bắt đổi mật khẩu `ubuntu` ở lần SSH đầu: làm việc đó trong terminal trước khi chạy script.

Cách làm tay:

1. Trên máy của bạn, tạo SSH key nếu chưa có: `ssh-keygen -t ed25519`. Dán **public key** (`~/.ssh/id_ed25519.pub`) vào trang tạo VPS.
2. Tạo VPS Ubuntu 24.04 LTS ở Singapore. Ghi lại địa chỉ IPv4.
3. Đăng nhập rồi cập nhật hệ thống và mở tường lửa. VPS của OVHcloud dùng user `ubuntu` thay vì `root`, nên chuyển sang root bằng `sudo -i`. Mọi lệnh trong tài liệu này chạy với quyền root.

```bash
ssh ubuntu@IP_VPS
sudo -i
apt update && apt -y full-upgrade && apt -y install git ufw unattended-upgrades
ufw allow OpenSSH && ufw allow 80/tcp && ufw allow 443 && ufw --force enable
```

4. Cài Docker theo trang chính thức: https://docs.docker.com/engine/install/ubuntu/ (mục "Install using the apt repository"). Kiểm tra: `docker compose version`.

Docker mở cổng không qua `ufw`. Gói này chỉ mở cổng của Caddy, database không ra ngoài.

## 3. DNS

### 3a. Chuyển DNS sang Cloudflare

1. Tạo tài khoản Cloudflare, chọn "Add a domain", nhập `postin.one`, chọn gói Free.
2. Cloudflare quét bản ghi cũ. **Xoá** bản ghi parking của Namecheap: CNAME `www` → `parkingpage.namecheap.com` và chuyển hướng `@`.
3. Cloudflare cho 2 nameserver. Trên Namecheap: Domain List → `postin.one` → Manage → mục Nameservers → chọn **Custom DNS** → nhập 2 nameserver đó → dấu tick để lưu.
4. Chờ Cloudflare báo domain "Active" (thường vài phút đến vài giờ).

Nếu muốn giữ DNS ở Namecheap: nhập cùng các bản ghi dưới đây ở Advanced DNS. Khi đó Namecheap chỉ giữ MX ở chế độ Mail Settings "Custom MX", và chế độ này tắt Email Forwarding.

### 3b. Bản ghi cho web

| Loại | Tên | Giá trị | Proxy |
|---|---|---|---|
| A | `@` | IP VPS | **DNS only** (đám mây xám) |
| A | `www` | IP VPS | **DNS only** |

Proxy phải tắt vì gói Free của Cloudflare chặn request lớn hơn 100 MB, còn video tối đa 250 MB. Tắt proxy thì Caddy cũng thấy đúng IP người dùng để giới hạn tần suất.

Kiểm tra từ máy bạn: `dig +short postin.one` và `dig +short www.postin.one` phải ra IP VPS.

## 4. Email

### 4a. Gửi thư bằng Resend

1. Tạo tài khoản Resend. Domains → Add Domain → `postin.one`, chọn vùng gần nhất (Tokyo).
2. Resend hiện các bản ghi cần thêm: DKIM là TXT tại `resend._domainkey`. SPF và bounce nằm ở subdomain `send`, có thể là MX cùng TXT hoặc CNAME, tuỳ lúc tạo. Thêm **đúng như Resend hiện** vào Cloudflare. Ô Tên chỉ ghi phần trước domain, ví dụ `send`, không ghi `send.postin.one`.
3. Bấm Verify trong Resend.
4. API Keys → tạo key quyền **Sending access**, giới hạn cho domain `postin.one`. Key chỉ hiện một lần: lưu vào trình quản lý mật khẩu.

Không cần sửa SPF ở gốc `@`, vì Resend dùng `send.postin.one`. Một tên chỉ được có **một** bản ghi SPF (`v=spf1 ...`).

### 4b. Nhận thư bằng Cloudflare Email Routing

1. Cloudflare → `postin.one` → Email → Email Routing → bật. Cloudflare tự thêm MX và SPF ở `@`.
2. Thêm địa chỉ đích (Gmail của bạn) và xác nhận qua thư.
3. Tạo `support@postin.one` và `dmarc@postin.one`, chuyển về Gmail đó.

### 4c. DMARC

Sau khi Resend báo đã xác minh, thêm bản ghi:

| Loại | Tên | Giá trị |
|---|---|---|
| TXT | `_dmarc` | `v=DMARC1; p=none; rua=mailto:dmarc@postin.one` |

Chạy `p=none` vài tuần, đọc báo cáo, rồi mới cân nhắc `p=quarantine`.

### 4d. Kiểm tra

Sau khi web chạy (bước 5), đăng ký một tài khoản bằng Gmail của bạn. Trong Gmail mở thư → "Show original": phải thấy `SPF: PASS`, `DKIM: PASS`, `DMARC: PASS`.

## 5. Chạy web

```bash
git clone URL_REPO_PUBLIC /opt/postin-one
cd /opt/postin-one/deploy
cp env.example .env && chmod 600 .env
# tạo secret ngẫu nhiên ngay trên máy chủ, không cần gõ hay dán
sed -i "s|^DB_PASSWORD=.*|DB_PASSWORD=$(openssl rand -hex 24)|" .env
sed -i "s|^ENCRYPTION_KEY=.*|ENCRYPTION_KEY=$(openssl rand -base64 32)|" .env
nano .env
```

Trong `nano`, điền:

- `REPO_URL`: URL repo public, không có `/` ở cuối.
- `SMTP_URL=smtps://resend:API_KEY_RESEND@smtp.resend.com:465`. Hoặc không mở `nano`, nhập key qua dấu nhắc ẩn từ máy của bạn:

  ```bash
  ssh -t ubuntu@IP_VPS 'read -rsp "Resend API key: " k; echo; sudo sed -i "s|^SMTP_URL=.*|SMTP_URL=smtps://resend:${k}@smtp.resend.com:465|" /opt/postin-one/deploy/.env && echo saved'
  ```
- Key các nền tảng: để trống, điền sau khi có app (mục 7).

Sau đó chép `ENCRYPTION_KEY` sang trình quản lý mật khẩu và chạy:

```bash
./up.sh
docker compose logs -f caddy app   # Ctrl+C để thoát
```

Caddy lấy chứng chỉ trong khoảng một phút. Mở https://postin.one: phải có ổ khoá và trang chủ. Chân trang có link mã nguồn trỏ tới `REPO_URL/tree/<commit>`.

Cập nhật bản mới: `cd /opt/postin-one && git pull && deploy/up.sh`.

## 6. Sao lưu ra ngoài máy

### 6a. Kho sao lưu trên R2

1. Cloudflare → R2 → tạo bucket `postinone-backup` (private).
2. R2 → Manage API tokens → tạo token quyền **Object Read & Write**, chỉ cho bucket đó. Ghi lại Access Key ID, Secret Access Key và endpoint `https://ACCOUNT_ID.r2.cloudflarestorage.com`.

```bash
cd /opt/postin-one/deploy
cp backup.env.example backup.env && chmod 600 backup.env
sed -i "s|^RESTIC_PASSWORD=.*|RESTIC_PASSWORD=$(openssl rand -base64 32)|" backup.env
nano backup.env
```

Trong `nano`, điền:

- `RESTIC_REPOSITORY=s3:https://ACCOUNT_ID.r2.cloudflarestorage.com/postinone-backup/postinone`
- `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`: key vừa tạo.
- `AWS_DEFAULT_REGION=auto` (R2 ký request cho vùng `auto`).

Chép `RESTIC_PASSWORD` sang trình quản lý mật khẩu. Sau đó:

```bash
docker compose run --rm backup init      # tạo kho, một lần
./backup.sh                              # chạy thử
docker compose run --rm backup snapshots # phải thấy một bản
echo '30 20 * * * root /opt/postin-one/deploy/backup.sh >> /var/log/postinone-backup.log 2>&1' > /etc/cron.d/postinone-backup
```

Cron chạy lúc 20:30 UTC (3:30 sáng giờ Việt Nam).

### 6b. Kiểm tra định kỳ

- Hằng tuần: `tail /var/log/postinone-backup.log` phải có dòng `backup done` của hôm qua. **Chưa có cảnh báo tự động khi sao lưu lỗi.**
- Hằng tháng: `docker compose run --rm backup check --read-data-subset=5%`.

### 6c. Khôi phục

Khôi phục trên cùng máy:

```bash
cd /opt/postin-one/deploy
docker compose run --rm backup snapshots   # chọn bản, hoặc dùng latest
./restore.sh latest                        # gõ RESTORE để xác nhận
./up.sh
```

`restore.sh` lấy file dump trước. Nếu bản sao lưu hỏng thì script dừng lại và chưa sửa gì. Sau đó script dừng app và thay database. Video không có trong bản sao lưu: bài đang chờ mà mất file video sẽ báo lỗi "The video file is missing", người dùng tải video lên lại.

Khôi phục khi mất cả VPS:

1. Làm mục 2 với VPS mới, đổi bản ghi A sang IP mới.
2. Làm mục 5 nhưng `ENCRYPTION_KEY` lấy từ trình quản lý mật khẩu, không tạo mới. Chạy `./up.sh` một lần.
3. Tạo `backup.env` với **đúng** `RESTIC_PASSWORD` và key cũ. Không chạy `init`.
4. Chạy `./restore.sh latest`, rồi `./up.sh`.

Lưu ý:

- Dữ liệu thay đổi sau lần sao lưu cuối sẽ mất.
- Database được dump trước video. Video xoá hoặc tải lên trong vài giây giữa hai bước có thể lệch với database.
- Khôi phục có thể đem lại dữ liệu người dùng đã xoá sau lần sao lưu đó. Khi đó phải xoá lại theo yêu cầu cũ.

## 7. Xác minh domain với TikTok

Làm sau khi tạo app trên https://developers.tiktok.com (xem `docs/TIKTOK.md`).

1. Trong app: mục **URL properties** (Verify properties) → thêm, chọn **Domain**, nhập `postin.one`.
2. TikTok cho một chuỗi chữ ký để đặt vào DNS. Tài liệu công khai không ghi loại bản ghi. Thường đó là TXT tại `@`: thêm đúng như portal hiện.
3. Một tên có nhiều bản ghi TXT được, nên chuỗi này không đụng SPF của Email Routing.
4. Chờ `dig +short TXT postin.one` thấy chuỗi đó, rồi bấm Verify.

TikTok yêu cầu verify mọi URL đã khai trước khi nộp duyệt: Web URL, Terms, Privacy, đều thuộc `postin.one`. Domain đã verify phủ mọi đường dẫn của nó. Địa chỉ trả lời 3xx bị coi là không hợp lệ, nên khai `https://postin.one/...`, đừng khai `www`.

## Nguồn đã đọc ngày 27/11/2026

- Docker trên Ubuntu: https://docs.docker.com/engine/install/ubuntu/
- Giới hạn 100 MB của Cloudflare: https://developers.cloudflare.com/support/troubleshooting/http-status-codes/4xx-client-error/error-413/
- Cloudflare Email Routing: https://developers.cloudflare.com/dns/manage-dns-records/how-to/email-records/
- Resend: https://resend.com/docs/send-with-smtp, https://resend.com/docs/dashboard/domains/add-domain, https://resend.com/pricing
- Namecheap DNS: https://www.namecheap.com/support/knowledgebase/article.aspx/317/2237/how-do-i-add-txtspfdkimdmarc-records-for-my-domain/
- DMARC: https://dmarc.org/overview/, https://support.google.com/mail/answer/81126
- R2: https://developers.cloudflare.com/r2/pricing/
- TikTok: https://developers.tiktok.com/doc/getting-started-create-an-app, https://developers.tiktok.com/doc/content-posting-api-media-transfer-guide
