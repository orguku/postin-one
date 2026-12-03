import { useState } from 'react';
import { api, useApi, type Channel } from '../api';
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
