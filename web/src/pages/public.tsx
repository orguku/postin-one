import type { ReactNode } from 'react';
import { useApi, type Me } from '../api';
import { LanguageSwitch, useT } from '../i18n';
import { Link } from '../router';
import { Brand, Sample, SourceLink } from '../ui';

const operator = 'Nguyễn Hồng Việt';
const email = 'hongviet.congviec@gmail.com';

const Mail = () => <a href={`mailto:${email}`}>{email}</a>;
const External = ({ href, children }: { href: string; children: string }) => (
  <a href={href} target="_blank" rel="noreferrer">
    {children}
  </a>
);

export function PublicPage({ children }: { children: ReactNode }) {
  const t = useT();
  const { data: me } = useApi<Me>('/me');
  return (
    <div className="public">
      <header>
        <Brand href="/" />
        <nav>
          <LanguageSwitch />
          {me ? (
            <Link className="button" href="/app">{t('Open app', 'Mở ứng dụng')}</Link>
          ) : (
            <>
              <Link href="/login">{t('Sign in', 'Đăng nhập')}</Link>
              <Link className="button" href="/register">{t('Create account', 'Tạo tài khoản')}</Link>
            </>
          )}
        </nav>
      </header>
      <main>{children}</main>
      <footer>
        <span>
          PostIn.one {t('is operated by', 'được vận hành bởi')} {operator}. {t('Contact', 'Liên hệ')}: <Mail />
        </span>
        <nav>
          <Link href="/terms">{t('Terms of Service', 'Điều khoản dịch vụ')}</Link>
          <Link href="/privacy">{t('Privacy Policy', 'Chính sách quyền riêng tư')}</Link>
          <SourceLink />
        </nav>
      </footer>
    </div>
  );
}

export function Landing() {
  const t = useT();
  const features = [
    [t('Calendar scheduling', 'Lên lịch trên calendar'), t('Pick a day and time for each video and see your week or month.', 'Chọn ngày giờ cho từng video và xem theo tuần hoặc tháng.')],
    [t('Preview before posting', 'Xem trước khi đăng'), t('Watch your video with its caption before you schedule it.', 'Xem video cùng nội dung trước khi lên lịch.')],
    [t('You decide every setting', 'Bạn quyết định mọi cài đặt'), t('Each channel has the settings its platform offers, such as who can view and what you declare about the content.', 'Mỗi kênh có các cài đặt mà nền tảng đó cung cấp, như ai được xem và bạn khai báo gì về nội dung.')],
    [t('Three platforms', 'Ba nền tảng'), t('Publish videos to TikTok, Facebook Pages and YouTube. For TikTok you can also send a video to your inbox and finish it in the app.', 'Đăng video lên TikTok, Facebook Page và YouTube. Với TikTok, bạn cũng có thể gửi vào hộp thư rồi hoàn tất trong app.')],
    [t('Several channels at once', 'Nhiều kênh một lúc'), t('Prepare a video once and schedule it for the channels you connect, with separate settings for each.', 'Chuẩn bị video một lần và lên lịch cho các kênh bạn kết nối, mỗi kênh có cài đặt riêng.')],
    [t('Video library', 'Thư viện video'), t('Upload MP4 videos up to 250 MB, with 2 GB of storage.', 'Tải video MP4 tối đa 250 MB, dung lượng 2 GB.')],
    [t('English and Vietnamese', 'Tiếng Anh và tiếng Việt'), t('Use PostIn.one in either language, on a computer or a phone.', 'Dùng PostIn.one bằng một trong hai ngôn ngữ, trên máy tính hoặc điện thoại.')],
  ];
  const steps = [
    t('Create your PostIn.one account.', 'Tạo tài khoản PostIn.one.'),
    t('Connect your TikTok account, Facebook Pages or YouTube channel. You sign in on the platform itself, so PostIn.one never sees that password.', 'Kết nối tài khoản TikTok, Facebook Page hoặc kênh YouTube. Bạn đăng nhập trên chính nền tảng, nên PostIn.one không thấy mật khẩu đó.'),
    t('Upload a video, write the caption, choose the settings and pick a time.', 'Tải video, viết nội dung, chọn cài đặt và thời điểm.'),
    t('At that time PostIn.one sends it. A platform can refuse or limit a post; the calendar shows the result.', 'Đến giờ, PostIn.one gửi video đi. Nền tảng có thể từ chối hoặc hạn chế bài; lịch đăng hiển thị kết quả.'),
  ];
  return (
    <>
      <div className="hero">
        <div>
        <h1>{t('Write your posts once. PostIn.one publishes them on time.', 'Soạn bài một lần. PostIn.one đăng đúng giờ.')}</h1>
        <p>{t('A video scheduling tool for creators and businesses: TikTok, Facebook Pages and YouTube.', 'Công cụ lên lịch video cho người sáng tạo và doanh nghiệp: TikTok, Facebook Page và YouTube.')}</p>
        <Link className="button big" href="/register">{t('Create a free account', 'Tạo tài khoản miễn phí')}</Link>
        </div>
        <Sample />
      </div>
      <div className="band">
        <h2>{t('What you can do', 'Bạn làm được gì')}</h2>
        <div className="features">
          {features.map(([name, text]) => (
            <div key={name}>
              <h3>{name}</h3>
              <p>{text}</p>
            </div>
          ))}
        </div>
      </div>
      <div className="band tinted">
        <h2>{t('How it works', 'Cách hoạt động')}</h2>
        <ol>
          {steps.map((step) => (
            <li key={step}>{step}</li>
          ))}
        </ol>
        <p>{t('You can disconnect a channel at any time. PostIn.one then deletes its access tokens and cancels waiting posts.', 'Bạn có thể ngắt kết nối kênh bất cứ lúc nào. Khi đó PostIn.one xoá token truy cập và huỷ các bài đang chờ.')}</p>
      </div>
      <div className="band">
        <h2>{t('Pricing', 'Giá')}</h2>
        <p>{t('PostIn.one is currently free and does not ask for a payment card. Paid plans, if introduced, will be announced before you are asked to pay.', 'PostIn.one hiện miễn phí và không yêu cầu thẻ thanh toán. Nếu có gói trả phí, chúng tôi sẽ thông báo trước khi thu tiền.')}</p>
        <p>{t('Questions?', 'Cần hỏi gì?')} <Mail /></p>
      </div>
    </>
  );
}

type Section = [heading: string, ...paragraphs: ReactNode[]];

function Legal({ title, updated, sections }: { title: string; updated: string; sections: Section[] }) {
  const t = useT();
  return (
    <article>
      <h1>{title}</h1>
      <small>{updated}</small>
      {sections.map(([heading, ...paragraphs]) => (
        <section key={heading}>
          <h2>{heading}</h2>
          {paragraphs.map((text, index) => (
            <p key={index}>{text}</p>
          ))}
        </section>
      ))}
    </article>
  );
}

// Every statement describes what the code does today. Update it together with
// any change to what is collected, sent, stored or deleted. No analytics,
// advertising or error monitoring service is part of this code.
export function Privacy() {
  const t = useT();
  return (
    <Legal
      title={t('Privacy Policy', 'Chính sách quyền riêng tư')}
      updated={t('Last updated: 8 December 2026', 'Cập nhật: 08/12/2026')}
      sections={[
        [t('Who we are', 'Chúng tôi là ai'), t(`PostIn.one is operated by ${operator}. For any privacy question or request, write to ${email}.`, `PostIn.one do ${operator} vận hành. Mọi câu hỏi hoặc yêu cầu về quyền riêng tư, hãy gửi tới ${email}.`)],
        [
          t('What we store', 'Dữ liệu chúng tôi lưu'),
          t('Your account: email address, whether and when it was confirmed, and a one-way hash of your password. An account whose address is not confirmed is deleted automatically about 48 hours after it was created.', 'Tài khoản: địa chỉ email, đã xác minh hay chưa và vào lúc nào, cùng bản hash một chiều của mật khẩu. Tài khoản chưa xác minh địa chỉ sẽ tự bị xoá khoảng 48 giờ sau khi tạo.'),
          t('Your content: the videos you upload with their file name, size and length, and your posts with their caption, settings, scheduled time, result and the publication reference from the platform.', 'Nội dung: video bạn tải lên cùng tên file, dung lượng, độ dài; bài đăng cùng nội dung, cài đặt, giờ hẹn, kết quả và mã đăng do nền tảng cấp.'),
          t('Service records: hashed sign-in session codes and their expiry, hashed one-time codes for email confirmation and password reset, temporary codes used while connecting a channel, token expiry times, upload and account creation times, and for each post an identifier of the request, the number of attempts, start and finish times and any error message from the platform.', 'Dữ liệu vận hành: bản hash của mã phiên đăng nhập và hạn dùng, bản hash của mã dùng một lần để xác minh email và đặt lại mật khẩu, mã tạm dùng khi kết nối kênh, hạn của token, thời điểm tạo tài khoản và tải file, và với mỗi bài: mã yêu cầu, số lần thử, giờ bắt đầu, kết thúc và thông báo lỗi từ nền tảng.'),
          t('To limit abuse, your network address and the email address typed at sign-in are held in server memory for counting periods of up to one hour, or one day for the number of account emails sent. They are not saved in our database for this purpose. An hourly cleanup removes them after the period ends, so they can remain up to about an hour longer; a restart removes them at once.', 'Để chống lạm dụng, địa chỉ mạng và email nhập khi đăng nhập được giữ trong bộ nhớ máy chủ theo kỳ đếm tối đa một giờ, hoặc một ngày đối với số thư tài khoản đã gửi. Chúng không được lưu vào database cho mục đích này. Lượt dọn mỗi giờ xoá chúng sau khi kỳ đếm kết thúc, nên có thể còn thêm khoảng một giờ; khởi động lại máy chủ sẽ xoá ngay.'),
          t('Server logs record errors and warnings, which can include internal post and channel numbers, file paths that contain your account number, error messages, and network addresses of failed connections.', 'Log máy chủ ghi lỗi và cảnh báo, có thể gồm số nội bộ của bài và kênh, đường dẫn file chứa số tài khoản của bạn, thông báo lỗi và địa chỉ mạng của kết nối lỗi.'),
        ],
        [
          t('TikTok data', 'Dữ liệu TikTok'),
          t('user.info.basic: your TikTok account identifier, display name and avatar address. We store them to show which account is connected.', 'user.info.basic: mã định danh tài khoản, tên hiển thị và địa chỉ ảnh đại diện. Chúng tôi lưu để hiển thị tài khoản đang kết nối.'),
          t('video.publish: permission to read your current posting options (nickname, username, avatar, allowed audiences, interaction settings and maximum video length), to publish the video you prepared with the settings you chose, and to check its status. The posting options are read when needed and are not stored.', 'video.publish: quyền đọc tuỳ chọn đăng hiện tại (nickname, username, ảnh đại diện, đối tượng được xem, cài đặt tương tác, độ dài video tối đa), đăng video bạn đã chuẩn bị với cài đặt bạn chọn và kiểm tra trạng thái. Tuỳ chọn đăng chỉ được đọc khi cần và không được lưu.'),
          t('video.upload: permission to send a video to your TikTok inbox so you can finish it in the TikTok app.', 'video.upload: quyền gửi video vào hộp thư TikTok để bạn hoàn tất trong app TikTok.'),
          t('We store the access token and refresh token that TikTok issues, encrypted. We do not sell TikTok data or use it for advertising.', 'Chúng tôi lưu access token và refresh token do TikTok cấp, ở dạng mã hoá. Chúng tôi không bán dữ liệu TikTok và không dùng cho quảng cáo.'),
        ],
        [
          t('Facebook data', 'Dữ liệu Facebook'),
          t('pages_show_list and pages_read_engagement: the list of Pages you share with us, with each Page identifier, name, picture address and your tasks on it. pages_manage_posts: permission to publish the videos, titles and text you prepare to the Pages you connect.', 'pages_show_list và pages_read_engagement: danh sách Trang bạn chia sẻ, gồm mã, tên, địa chỉ ảnh của mỗi Trang và vai trò của bạn. pages_manage_posts: quyền đăng video, tiêu đề và nội dung bạn chuẩn bị lên các Trang bạn kết nối.'),
          t('We keep the Page identifier, name, picture address and the Page access token, encrypted. The personal access token used while connecting is not stored.', 'Chúng tôi lưu mã, tên, địa chỉ ảnh và Page access token (đã mã hoá). Token cá nhân dùng trong lúc kết nối không được lưu.'),
          t('To delete this data, disconnect the Page in PostIn.one, delete your account, or write to us. Facebook offers no way to withdraw access for a single Page from our side: also remove PostIn.one in your Facebook settings, under Business Integrations.', 'Để xoá dữ liệu này, hãy ngắt kết nối Trang trong PostIn.one, xoá tài khoản, hoặc gửi email cho chúng tôi. Phía chúng tôi không thu hồi được quyền cho riêng một Trang: hãy gỡ thêm PostIn.one trong cài đặt Facebook, mục Business Integrations.'),
        ],
        [
          t('YouTube and Google data', 'Dữ liệu YouTube và Google'),
          <>
            {t('PostIn.one uses YouTube API Services. By connecting a YouTube channel you agree to be bound by the ', 'PostIn.one sử dụng YouTube API Services. Khi kết nối kênh YouTube, bạn đồng ý tuân theo ')}
            <External href="https://www.youtube.com/t/terms">{t('YouTube Terms of Service', 'Điều khoản dịch vụ YouTube')}</External>
            {t('. Google handles data under the ', '. Google xử lý dữ liệu theo ')}
            <External href="https://www.google.com/policies/privacy">{t('Google Privacy Policy', 'Chính sách quyền riêng tư của Google')}</External>.
          </>,
          t('youtube.readonly: the identifier, name and picture address of your channel, to show which channel is connected. youtube.upload: permission to upload the videos you prepare, with their title, description, visibility, made-for-kids and synthetic content declarations. We store these channel details and the access and refresh tokens, encrypted. We do not read your other videos or your viewers.', 'youtube.readonly: mã, tên và địa chỉ ảnh kênh của bạn, để hiển thị kênh đang kết nối. youtube.upload: quyền tải lên video bạn chuẩn bị, kèm tiêu đề, mô tả, chế độ hiển thị, khai báo dành cho trẻ em và nội dung tổng hợp. Chúng tôi lưu thông tin kênh này cùng access token và refresh token đã mã hoá. Chúng tôi không đọc các video khác hay dữ liệu người xem của bạn.'),
          t("PostIn.one's use of information received from Google APIs adheres to the Google API Services User Data Policy, including the Limited Use requirements. We do not sell it, use it for advertising, or let people read it except as that policy allows.", 'Việc PostIn.one sử dụng thông tin nhận từ Google API tuân theo Google API Services User Data Policy, gồm cả yêu cầu Limited Use. Chúng tôi không bán, không dùng cho quảng cáo, và không để người khác đọc, trừ trường hợp chính sách đó cho phép.'),
          t('We use Google user data only to show the connected channel, to upload the videos you ask us to upload and to keep that connection working. We do not use it to develop or train AI models. It is processed by the provider that hosts our servers and kept in encrypted backups by our storage provider. If an upload fails, the email about it can include the error message from YouTube and passes through our email provider. Otherwise we share it only with Google itself, or when the law requires it.', 'Chúng tôi chỉ dùng dữ liệu người dùng Google để hiển thị kênh đã kết nối, tải lên video bạn yêu cầu và duy trì kết nối đó. Chúng tôi không dùng dữ liệu này để phát triển hay huấn luyện mô hình AI. Dữ liệu được nhà cung cấp máy chủ xử lý, và nằm trong bản sao lưu đã mã hoá ở nhà cung cấp lưu trữ. Nếu tải lên bị lỗi, thư báo lỗi có thể chứa thông báo lỗi của YouTube và đi qua nhà cung cấp email. Ngoài ra, chúng tôi chỉ chia sẻ với chính Google, hoặc khi pháp luật yêu cầu.'),
          <>
            {t('Disconnecting the channel deletes this data at once and asks Google to revoke our access, unless another connection to the same channel in PostIn.one still uses it. Error messages received from a platform stay in your post history until you delete your account. You can also revoke access at ', 'Ngắt kết nối kênh sẽ xoá ngay dữ liệu này và yêu cầu Google thu hồi quyền truy cập, trừ khi một kết nối khác tới cùng kênh đó trong PostIn.one vẫn đang dùng. Thông báo lỗi nhận từ nền tảng vẫn nằm trong lịch sử bài đăng đến khi bạn xoá tài khoản. Bạn cũng có thể thu hồi quyền tại ')}
            <External href="https://security.google.com/settings/security/permissions">{t('Google security settings', 'cài đặt bảo mật Google')}</External>
            {t('. We check connected channels about once a week. We delete the stored channel data when we find that access has ended, or when we could not confirm it for 29 days.', '. Chúng tôi kiểm tra các kênh đã kết nối khoảng mỗi tuần một lần. Chúng tôi xoá dữ liệu kênh đã lưu khi thấy quyền đã hết, hoặc khi 29 ngày liền không xác nhận được.')}
          </>,
        ],
        [
          t('Who receives data', 'Ai nhận dữ liệu'),
          t('We send email to confirm your address, to reset your password and to tell you that a post failed, including the reason. The email delivery provider processes your address and these messages.', 'Chúng tôi gửi email để xác minh địa chỉ, đặt lại mật khẩu và báo bài đăng bị lỗi kèm lý do. Nhà cung cấp dịch vụ email xử lý địa chỉ của bạn và các thư này.'),
          t('Each platform you connect (TikTok, Facebook or YouTube) receives the video, text and settings you ask us to send to it, and the codes and requests needed to connect, check and revoke access, under its own privacy policy. Your browser loads profile pictures directly from those platforms, which then see your network address. The provider that hosts our servers processes data in order to run them. A separate storage provider keeps our encrypted backups and cannot read them. We may disclose information when the law requires it. We do not sell personal information. The site uses no analytics or advertising trackers.', 'Mỗi nền tảng bạn kết nối (TikTok, Facebook hoặc YouTube) nhận video, nội dung và cài đặt bạn yêu cầu gửi đến đó, cùng mã và yêu cầu cần để kết nối, kiểm tra và thu hồi quyền, theo chính sách riêng của họ. Trình duyệt của bạn tải ảnh đại diện trực tiếp từ các nền tảng đó, nên họ thấy địa chỉ mạng của bạn. Nhà cung cấp máy chủ xử lý dữ liệu để vận hành máy chủ. Một nhà cung cấp lưu trữ khác giữ bản sao lưu đã mã hoá và không đọc được chúng. Chúng tôi có thể cung cấp thông tin khi pháp luật yêu cầu. Chúng tôi không bán thông tin cá nhân. Trang không dùng công cụ theo dõi phân tích hay quảng cáo.'),
        ],
        [
          t('How we protect data', 'Cách chúng tôi bảo vệ dữ liệu'),
          t('Connections between your browser and PostIn.one, and between PostIn.one and the platforms, use HTTPS. Access and refresh tokens from Google, TikTok and Facebook are encrypted with AES-256-GCM before they are stored. The key is kept outside the database and its backups. Passwords and sign-in session codes are stored only as hashes.', 'Kết nối giữa trình duyệt của bạn với PostIn.one, và giữa PostIn.one với các nền tảng, dùng HTTPS. Access token và refresh token của Google, TikTok và Facebook được mã hoá bằng AES-256-GCM trước khi lưu. Khoá mã hoá nằm ngoài database và bản sao lưu. Mật khẩu và mã phiên đăng nhập chỉ được lưu ở dạng hash.'),
          t('Each account can reach only its own channels, videos and posts. The database is not reachable from the internet. Our server is protected by a firewall, accepts administrator sign-in only with a cryptographic key and installs security updates automatically. No system is completely secure; if you find a security problem, please write to us.', 'Mỗi tài khoản chỉ truy cập được kênh, video và bài đăng của mình. Database không truy cập được từ internet. Máy chủ có tường lửa, chỉ cho quản trị viên đăng nhập bằng khoá mật mã và tự cài bản cập nhật bảo mật. Không hệ thống nào an toàn tuyệt đối; nếu bạn phát hiện vấn đề bảo mật, hãy gửi email cho chúng tôi.'),
        ],
        [t('Cookies and browser storage', 'Cookie và bộ nhớ trình duyệt'), t('One cookie keeps you signed in for up to 30 days. Your browser also stores the interface language.', 'Một cookie giữ đăng nhập tối đa 30 ngày. Trình duyệt cũng lưu ngôn ngữ giao diện.')],
        [
          t('How long we keep data, and deletion', 'Thời gian lưu và xoá dữ liệu'),
          t('A video is deleted automatically once every post that uses it is finished: about 24 hours after a post was published or delivered, and about 3 days after a post failed or was canceled. A video stays while a post that uses it is waiting or being sent. A video that no post uses stays until you delete it. You can delete a video unless a post that is waiting or being sent uses it.', 'Video tự bị xoá khi mọi bài dùng nó đã xong: khoảng 24 giờ sau khi bài đã đăng hoặc đã gửi, và khoảng 3 ngày sau khi bài bị lỗi hoặc bị huỷ. Video còn bài đang chờ hoặc đang gửi thì được giữ. Video chưa dùng cho bài nào được giữ đến khi bạn xoá. Bạn xoá được video, trừ khi có bài đang chờ hoặc đang gửi dùng nó.'),
          t('When you disconnect a channel, we immediately delete its stored account details and tokens, cancel its waiting posts and ask the platform to revoke access where it allows that for one account. That request can fail without a message to you, so also check the list of connected apps in the platform’s own settings. We also delete the publication references the platform gave us. A video already being sent at that moment may still reach the platform. Your post history stays until you delete your account.', 'Khi bạn ngắt kết nối kênh, chúng tôi xoá ngay thông tin tài khoản và token đã lưu, huỷ các bài đang chờ và yêu cầu nền tảng thu hồi quyền nếu nền tảng cho phép làm với riêng một tài khoản. Yêu cầu này có thể thất bại mà bạn không được báo, nên hãy kiểm tra thêm danh sách ứng dụng đã kết nối trong cài đặt của nền tảng. Chúng tôi cũng xoá mã đăng mà nền tảng đã cấp. Video đang được gửi đúng lúc đó vẫn có thể tới nền tảng. Lịch sử bài đăng được giữ đến khi bạn xoá tài khoản.'),
          t('When you delete your account in the Account screen, we ask the connected platforms to revoke access where they allow it, and delete your account, channels, tokens, posts and videos from our database and storage. A file that cannot be removed at once is removed by a later automatic cleanup. A video already being sent at that moment may still reach the platform, and content already published stays on the platform.', 'Khi bạn xoá tài khoản ở màn Tài khoản, chúng tôi yêu cầu các nền tảng đã kết nối thu hồi quyền nếu họ cho phép, và xoá tài khoản, kênh, token, bài đăng và video khỏi database và nơi lưu trữ. File chưa xoá được ngay sẽ được dọn tự động sau đó. Video đang được gửi đúng lúc đó vẫn có thể tới nền tảng, và nội dung đã đăng vẫn ở trên nền tảng.'),
          t('Once a day we back up the database to a separate storage provider, encrypted on our server before it leaves it. Videos are not backed up. Each backup is kept for 14 days and then deleted, so data you delete from the database, including posts, channels, tokens and whole accounts, can remain in backups for up to about 15 days. We use backups only to restore the service after a failure.', 'Mỗi ngày chúng tôi sao lưu database sang một nhà cung cấp lưu trữ riêng, mã hoá trên máy chủ của chúng tôi trước khi gửi đi. Video không được sao lưu. Mỗi bản sao lưu được giữ 14 ngày rồi xoá, nên dữ liệu bạn đã xoá khỏi database, kể cả bài đăng, kênh, token và cả tài khoản, có thể còn trong bản sao lưu tối đa khoảng 15 ngày. Chúng tôi chỉ dùng bản sao lưu để khôi phục dịch vụ khi có sự cố.'),
        ],
        [t('Your choices', 'Quyền của bạn'), t(`You can ask to access, correct, export or erase your personal information by writing to ${email}.`, `Bạn có thể yêu cầu xem, sửa, xuất hoặc xoá thông tin cá nhân bằng cách gửi email tới ${email}.`)],
        [t('Changes', 'Thay đổi'), t('We will publish changes on this page and update the date above.', 'Chúng tôi công bố thay đổi trên trang này và cập nhật ngày phía trên.')],
      ]}
    />
  );
}

export function Terms() {
  const t = useT();
  return (
    <Legal
      title={t('Terms of Service', 'Điều khoản dịch vụ')}
      updated={t('Last updated: 28 November 2026', 'Cập nhật: 28/11/2026')}
      sections={[
        [t('Agreement', 'Thoả thuận'), t(`PostIn.one is operated by ${operator}. By creating an account or using the service you agree to these terms and to the Privacy Policy.`, `PostIn.one do ${operator} vận hành. Khi tạo tài khoản hoặc sử dụng dịch vụ, bạn đồng ý với điều khoản này và Chính sách quyền riêng tư.`)],
        [t('The service', 'Dịch vụ'), t('PostIn.one lets you upload, preview, schedule and publish videos to social accounts you connect. Features depend on what each platform allows and can change.', 'PostIn.one cho phép tải lên, xem trước, lên lịch và đăng video lên tài khoản mạng xã hội bạn kết nối. Tính năng phụ thuộc vào quy định của từng nền tảng và có thể thay đổi.')],
        [t('Your account', 'Tài khoản'), t('You must be at least 18 years old. Keep your sign-in details secure; you are responsible for activity in your account. Connect only accounts you own or are authorised to manage.', 'Bạn phải đủ 18 tuổi. Hãy giữ an toàn thông tin đăng nhập; bạn chịu trách nhiệm về hoạt động trong tài khoản. Chỉ kết nối tài khoản bạn sở hữu hoặc được phép quản lý.')],
        [t('Connected platforms', 'Nền tảng được kết nối'), t('Follow the terms and policies of every platform you connect. When you post to TikTok you also agree to the TikTok Terms of Service, Community Guidelines and Music Usage Confirmation, and to the Branded Content Policy for branded content. When you post to Facebook you agree to Meta’s terms and community standards. PostIn.one is independent and is not endorsed by or affiliated with TikTok, Meta, YouTube or Google.', 'Tuân thủ điều khoản và chính sách của mọi nền tảng bạn kết nối. Khi đăng lên TikTok, bạn cũng đồng ý với Điều khoản dịch vụ, Tiêu chuẩn cộng đồng và Music Usage Confirmation của TikTok, cùng Branded Content Policy đối với nội dung được tài trợ. Khi đăng lên Facebook, bạn đồng ý với điều khoản và tiêu chuẩn cộng đồng của Meta. PostIn.one độc lập, không được TikTok, Meta, YouTube hay Google bảo trợ và không liên kết với họ.'),
          <>
            {t('PostIn.one uses YouTube API Services. By using the YouTube features you agree to be bound by the ', 'PostIn.one sử dụng YouTube API Services. Khi dùng tính năng YouTube, bạn đồng ý tuân theo ')}
            <External href="https://www.youtube.com/t/terms">{t('YouTube Terms of Service', 'Điều khoản dịch vụ YouTube')}</External>.
          </>],
        [t('Your content', 'Nội dung của bạn'), t('You keep ownership of your content. You allow us to store, process and send it only as needed to provide the service. You confirm you have the rights to everything you upload, including music.', 'Bạn giữ quyền sở hữu nội dung. Bạn cho phép chúng tôi lưu, xử lý và gửi nội dung chỉ trong phạm vi cần thiết để cung cấp dịch vụ. Bạn xác nhận có quyền với mọi thứ bạn tải lên, kể cả nhạc.')],
        [t('Acceptable use', 'Sử dụng hợp lệ'), t('Do not publish unlawful, infringing, deceptive, hateful or sexually exploitative content, send spam, copy other people’s content without permission, get around platform limits, or attack or overload the service. We may suspend accounts that do.', 'Không đăng nội dung trái pháp luật, xâm phạm quyền, gây hiểu lầm, thù ghét hoặc bóc lột tình dục; không gửi spam, sao chép nội dung của người khác khi chưa được phép, lách giới hạn của nền tảng, tấn công hoặc làm quá tải dịch vụ. Chúng tôi có thể tạm khoá tài khoản vi phạm.')],
        [t('Price and ending your use', 'Giá và ngừng sử dụng'), t('The service is currently free; paid plans would be announced before you are asked to pay. You can delete your account at any time. We may change or discontinue the service.', 'Dịch vụ hiện miễn phí; nếu có gói trả phí sẽ được thông báo trước khi thu tiền. Bạn có thể xoá tài khoản bất cứ lúc nào. Chúng tôi có thể thay đổi hoặc ngừng dịch vụ.')],
        [t('No warranty and limit of liability', 'Không bảo đảm và giới hạn trách nhiệm'), t('The service is provided as it is. We do not promise it is uninterrupted or that every post is published on time, because publishing also depends on third parties. To the extent the law allows, we are not liable for indirect loss such as lost profit, audience or data. These terms do not limit rights that the law does not allow to be limited.', 'Dịch vụ được cung cấp theo hiện trạng. Chúng tôi không cam kết dịch vụ không gián đoạn hay mọi bài đều đăng đúng giờ, vì việc đăng còn phụ thuộc bên thứ ba. Trong phạm vi pháp luật cho phép, chúng tôi không chịu trách nhiệm về thiệt hại gián tiếp như mất lợi nhuận, người xem hoặc dữ liệu. Điều khoản này không hạn chế những quyền mà pháp luật không cho phép hạn chế.')],
        [t('Governing law', 'Luật áp dụng'), t('These terms are governed by the laws of Vietnam.', 'Điều khoản này tuân theo pháp luật Việt Nam.')],
        [t('Open source and contact', 'Mã nguồn mở và liên hệ'), t(`PostIn.one is open source software under the GNU Affero General Public License version 3, based on Postiz. Changes to these terms are published here. Questions: ${email}.`, `PostIn.one là phần mềm mã nguồn mở theo giấy phép GNU Affero General Public License phiên bản 3, dựa trên Postiz. Thay đổi điều khoản được công bố tại đây. Liên hệ: ${email}.`)],
      ]}
    />
  );
}
