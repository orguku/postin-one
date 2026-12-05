import { useState } from 'react';
import { useApi, type Status } from './api';
import { useLanguage, useT } from './i18n';
import { Link } from './router';

export function Brand({ href }: { href: string }) {
  return (
    <Link href={href} className="brand">
      <img src="/logo.svg" alt="" width="40" height="40" />
      PostIn.one
    </Link>
  );
}

// YouTube's branding rules: where channel data shows, the YouTube icon sits
// beside it and links back to YouTube. The icon is the official file from
// brand.youtube, unchanged.
export function YouTubeMark({ channelId }: { channelId?: string }) {
  const href = channelId ? `https://www.youtube.com/channel/${encodeURIComponent(channelId)}` : 'https://www.youtube.com';
  return (
    <a className="youtube-mark" href={href} target="_blank" rel="noreferrer" onClick={(e) => e.stopPropagation()}>
      <img src="/youtube-icon.png" alt="YouTube" height="20" />
    </a>
  );
}

// AGPL-3.0: people using the site must be able to get the source it runs.
export function SourceLink() {
  const t = useT();
  const { data } = useApi<{ source: string }>('/about');
  if (!data?.source) return null;
  return (
    <a href={data.source} target="_blank" rel="noreferrer">
      {t('Source code', 'Mã nguồn')} (AGPL-3.0)
    </a>
  );
}

export function ErrorText({ error }: { error?: { message: string } | string | null }) {
  if (!error) return null;
  return (
    <p className="error" role="alert">
      {typeof error === 'string' ? error : error.message}
    </p>
  );
}

// A destructive button asks once more in place.
export function ConfirmButton({ label, confirm, onConfirm }: { label: string; confirm: string; onConfirm: () => void }) {
  const t = useT();
  const [asking, setAsking] = useState(false);
  if (!asking)
    return (
      <button type="button" className="ghost danger" onClick={() => setAsking(true)}>
        {label}
      </button>
    );
  return (
    <span className="confirm">
      {confirm}
      <button type="button" className="danger" onClick={() => (setAsking(false), onConfirm())}>
        {label}
      </button>
      <button type="button" className="ghost" onClick={() => setAsking(false)}>
        {t('Keep', 'Giữ lại')}
      </button>
    </span>
  );
}

export function useStatusName() {
  const t = useT();
  // a Facebook "delivered" post is a draft left on the Page, not an inbox item
  return (status: Status, platform?: string) =>
    ({
      scheduled: t('Waiting', 'Đang chờ'),
      publishing: t('Posting', 'Đang đăng'),
      published: t('Published', 'Đã đăng'),
      inbox: platform === 'facebook' ? t('Draft saved', 'Đã lưu nháp') : t('Sent to inbox', 'Đã vào hộp thư'),
      failed: t('Failed', 'Lỗi'),
      canceled: t('Canceled', 'Đã huỷ'),
    })[status];
}

export function useLocale() {
  return useLanguage().language === 'vi' ? 'vi-VN' : 'en-GB';
}

// A picture of the video: the browser shows the frame at half a second.
// ponytail: loads part of each video; make thumbnails on the server if lists grow.
// Official files only, resized and otherwise unchanged: the TikTok developer
// logo pack and Meta's secondary Facebook logo, the one meant for Facebook Blue.
const logos: Record<string, string> = { youtube: '/youtube-icon.png', tiktok: '/brand/tiktok.png', facebook: '/brand/facebook.png' };

// Done videos are deleted after a while; the platform's mark stands in for them.
export function Thumb({ mediaId, platform = '' }: { mediaId: number | null; platform?: string }) {
  if (!mediaId) {
    return (
      <span className={`thumb ${platform}`} aria-hidden="true">
        {logos[platform] && <img src={logos[platform]} alt="" />}
      </span>
    );
  }
  return <video className="thumb" src={`/api/media/${mediaId}/file#t=0.5`} preload="metadata" muted playsInline tabIndex={-1} aria-hidden="true" />;
}

// A drawing of a timeline for the public pages, not anyone's data.
export function Sample() {
  const t = useT();
  // CC0 photos from StockSnap: OJNJP03ZA3, HOT99SLGGV, C8QUV9KGQM
  const rows = [
    ['11:00', t('Light review', 'Review đèn livestream'), 'next', 'light'],
    ['16:45', t('Weekend questions', 'Hỏi đáp cuối tuần'), '', 'questions'],
    ['09:00', t('Behind the scenes', 'Hậu trường buổi chụp'), 'published', 'behind'],
  ];
  return (
    <div className="timeline sample" aria-hidden="true">
      <ol>
        {rows.map(([time, title, state, photo]) => (
          <li key={time} className={state}>
            <time>{time}</time>
            <span className="dot" />
            <div className="entry grow">
              <img className="thumb" src={`/sample/${photo}.jpg`} alt="" />
              <b className="grow">{title}</b>
            </div>
          </li>
        ))}
      </ol>
    </div>
  );
}

export const megabytes = (bytes: number) => `${(bytes / 1048576).toFixed(1)} MB`;
