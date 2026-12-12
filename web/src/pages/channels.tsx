import { useState } from 'react';
import { api, useApi, type Channel } from '../api';
import { Card } from './email';
import { useT } from '../i18n';
import { platforms } from '../platforms';
import { ConfirmButton, ErrorText, YouTubeMark } from '../ui';

export function Channels() {
  const t = useT();
  const { data: channels, error, reload } = useApi<Channel[]>('/channels');
  const { data: available } = useApi<string[]>('/platforms');
  const [problem, setProblem] = useState('');
  const result = new URLSearchParams(location.search).get('connect');

  const connect = (platform: string) =>
    api<{ url: string }>(`/channels/connect/${platform}`, 'POST').then(
      ({ url }) => (location.href = url),
      (reason) => setProblem(reason.message)
    );
  const [shared, setShared] = useState<{ platform: string; link: string; copied: boolean }>();
  const share = (platform: string) =>
    api<{ link: string }>(`/channels/connect/${platform}?share=1`, 'POST').then(
      ({ link }) =>
        navigator.clipboard.writeText(link).then(
          () => setShared({ platform, link, copied: true }),
          () => setShared({ platform, link, copied: false })
        ),
      (reason) => setProblem(reason.message)
    );
  const disconnect = (id: number) =>
    api(`/channels/${id}`, 'DELETE').then(reload, (reason) => setProblem(reason.message));

  return (
    <section>
      <h1>{t('Channels', 'Kênh')}</h1>
      {result === 'ok' && <p className="success">{t('Channel connected.', 'Đã kết nối kênh.')}</p>}
      {result === 'canceled' && <p className="note">{t('Connection canceled.', 'Bạn đã huỷ kết nối.')}</p>}
      {result === 'error' && (
        <ErrorText error={t('The channel could not be connected. Try again and allow every permission.', 'Chưa kết nối được kênh. Hãy thử lại và cấp đủ quyền.')} />
      )}
      <ErrorText error={problem || error} />
      <div className="actions">
        {available?.map((platform) => (
          <button key={platform} onClick={() => connect(platform)}>
            {t('Connect', 'Kết nối')} {platforms[platform]?.name ?? platform}
          </button>
        ))}
      </div>
      {!!available?.length && (
        <div className="actions">
          <span className="note">{t('Link to send to someone else:', 'Link gửi cho người khác:')}</span>
          {available.map((platform) => (
            <button key={platform} className="ghost" onClick={() => share(platform)}>
              {platforms[platform]?.name ?? platform}
            </button>
          ))}
        </div>
      )}
      {shared && (
        <div className="field">
          <span>
            {platforms[shared.platform]?.name ?? shared.platform}:{' '}
            {shared.copied ? t('link copied.', 'đã chép link.') : t('copy this link.', 'hãy chép link này.')}
          </span>
          <input readOnly value={shared.link} onFocus={(e) => e.target.select()} />
          <small className="note">
            {t(
              'Whoever opens it can connect their account to your PostIn.one, in any browser, without signing in. It works once, for 24 hours. It also lets you add another account of yours: open it in a private window.',
              'Ai mở link đều kết nối được tài khoản của họ vào PostIn.one của bạn, trên bất kỳ trình duyệt nào, không cần đăng nhập. Link dùng một lần, trong 24 giờ. Bạn cũng dùng được để thêm tài khoản khác của mình: mở link trong cửa sổ ẩn danh.'
            )}
          </small>
        </div>
      )}
      {available?.length === 0 && (
        <p className="note">{t('No platform is configured on this server yet.', 'Máy chủ chưa cấu hình nền tảng nào.')}</p>
      )}
      {channels?.length === 0 && <p className="empty">{t('No channels yet. Connect one to schedule a post.', 'Chưa có kênh. Hãy kết nối một kênh để lên lịch.')}</p>}
      <ul className="list">
        {channels?.map((channel) => (
          <li key={channel.id}>
            {channel.avatar && <img className="avatar" src={channel.avatar} alt="" />}
            <div className="grow">
              <strong>{channel.name}</strong>
              <small>
                {channel.platform === 'youtube' && <YouTubeMark channelId={channel.account_id} />}
                {platforms[channel.platform]?.name ?? channel.platform}
              </small>
            </div>
            <button className="ghost" onClick={() => connect(channel.platform)}>
              {t('Reconnect', 'Kết nối lại')}
            </button>
            <ConfirmButton
              label={t('Disconnect', 'Ngắt kết nối')}
              confirm={t('Waiting posts on this channel will be canceled.', 'Các bài đang chờ của kênh này sẽ bị huỷ.')}
              onConfirm={() => disconnect(channel.id)}
            />
          </li>
        ))}
      </ul>
    </section>
  );
}

// the code follows "#", so it never reaches server logs
const shareState = () => location.hash.slice(1);

// Connect opens a shared link, often in a browser where nobody is signed in.
export function Connect() {
  const t = useT();
  const result = new URLSearchParams(location.search).get('connect');
  const { data, error } = useApi<{ platform: string; owner: string; url: string }>(
    result ? null : `/connect/${encodeURIComponent(shareState())}`
  );
  const name = data && (platforms[data.platform]?.name ?? data.platform);
  return (
    <Card title={t('Connect a channel', 'Kết nối kênh')}>
      {result === 'ok' ? (
        <p className="success">{t('Channel connected. You can close this page.', 'Đã kết nối kênh. Bạn có thể đóng trang này.')}</p>
      ) : result === 'canceled' ? (
        <p className="note">{t('Connection canceled.', 'Bạn đã huỷ kết nối.')}</p>
      ) : result ? (
        <ErrorText error={t('The channel could not be connected. The link may have expired: ask for a new one.', 'Chưa kết nối được kênh. Có thể link đã hết hạn: hãy xin link mới.')} />
      ) : error ? (
        <ErrorText error={error} />
      ) : data ? (
        <>
          <p>
            {t(
              `${data.owner} asks you to connect a ${name} account to their PostIn.one. They will then be able to publish videos on it until you or they disconnect it.`,
              `${data.owner} mời bạn kết nối một tài khoản ${name} vào PostIn.one của họ. Sau đó họ đăng được video lên tài khoản này cho đến khi bạn hoặc họ ngắt kết nối.`
            )}
          </p>
          <p className="note">
            {t(
              `${name} uses the account signed in on this browser. For another account, sign out of ${name} first or open this link in a private window.`,
              `${name} dùng tài khoản đang đăng nhập trên trình duyệt này. Muốn dùng tài khoản khác, hãy đăng xuất ${name} trước hoặc mở link trong cửa sổ ẩn danh.`
            )}
          </p>
          <a className="button" href={data.url}>{t(`Continue with ${name}`, `Tiếp tục với ${name}`)}</a>
        </>
      ) : (
        <p className="loading">…</p>
      )}
    </Card>
  );
}
