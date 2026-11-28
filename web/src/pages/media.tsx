import { useState } from 'react';
import { api, useApi, type Media, type Me } from '../api';
import { useT } from '../i18n';
import { ConfirmButton, ErrorText, megabytes } from '../ui';

export function useUpload(onDone: (media: Media) => void) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const upload = (file: File) => {
    const form = new FormData();
    form.append('file', file);
    setBusy(true);
    setError('');
    api<Media>('/media', 'POST', form)
      .then(onDone, (reason) => setError(reason.message))
      .finally(() => setBusy(false));
  };
  return { upload, busy, error };
}

export function UploadButton({ upload, busy }: { upload: (file: File) => void; busy: boolean }) {
  const t = useT();
  return (
    <label className={busy ? 'upload busy' : 'upload'}>
      <b>{busy ? t('Uploading…', 'Đang tải lên…') : t('Upload an MP4 video', 'Tải lên video MP4')}</b>
      <small>{t('Click to choose a file, up to 250 MB', 'Bấm để chọn file, tối đa 250 MB')}</small>
      <input
        type="file"
        accept="video/mp4"
        disabled={busy}
        onChange={(e) => {
          const file = e.target.files?.[0];
          if (file) upload(file);
          e.target.value = '';
        }}
      />
    </label>
  );
}

export function Library({ me, onChange }: { me: Me; onChange: () => void }) {
  const t = useT();
  const { data: media, error, reload } = useApi<Media[]>('/media');
  const [problem, setProblem] = useState('');
  const changed = () => (reload(), onChange());
  const uploader = useUpload(changed);
  return (
    <section>
      <h1>{t('Videos', 'Video')}</h1>
      <p>
        {t('Storage used', 'Đã dùng')}: {megabytes(me.used_bytes)} / {megabytes(me.quota_bytes)}
      </p>
      <progress value={me.used_bytes} max={me.quota_bytes} />
      <p className="note">
        {t(
          'A video is deleted automatically once all its posts are finished: 24 hours after a post was published, or 3 days after a post failed or was canceled.',
          'Video tự bị xoá khi mọi bài dùng nó đã xong: 24 giờ sau khi bài đã đăng, hoặc 3 ngày sau khi bài bị lỗi hay bị huỷ.'
        )}
      </p>
      <UploadButton {...uploader} />
      <ErrorText error={uploader.error || problem || error} />
      {media?.length === 0 && <p className="empty">{t('No videos yet.', 'Chưa có video.')}</p>}
      <div className="grid">
        {media?.map((item) => (
          <figure key={item.id}>
            <video src={`/api/media/${item.id}/file`} controls preload="metadata" />
            <figcaption>
              <strong>{item.name}</strong>
              <small>
                {Math.round(item.duration)}s · {megabytes(item.size)}
              </small>
              <ConfirmButton
                label={t('Delete', 'Xoá')}
                confirm={t('This cannot be undone.', 'Không thể hoàn tác.')}
                onConfirm={() => api(`/media/${item.id}`, 'DELETE').then(changed, (reason) => setProblem(reason.message))}
              />
            </figcaption>
          </figure>
        ))}
      </div>
    </section>
  );
}
