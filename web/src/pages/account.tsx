import { useState, type FormEvent } from 'react';
import { api, type Me } from '../api';
import { useT } from '../i18n';
import { navigate } from '../router';
import { ErrorText } from '../ui';

export function Account({ me }: { me: Me }) {
  const t = useT();
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const remove = (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    api('/me', 'DELETE', { password }).then(
      () => navigate('/'),
      (reason) => (setError(reason.message), setBusy(false))
    );
  };
  return (
    <section className="narrow">
      <h1>{t('Account', 'Tài khoản')}</h1>
      <p>{me.email}</p>
      <form onSubmit={remove}>
        <h2>{t('Delete account', 'Xoá tài khoản')}</h2>
        <p>
          {t(
            'This disconnects your channels and permanently deletes your videos, posts and account. Content already published on a platform stays there.',
            'Việc này ngắt kết nối các kênh và xoá vĩnh viễn video, bài đăng và tài khoản. Nội dung đã đăng trên nền tảng vẫn còn ở đó.'
          )}
        </p>
        <label className="field">
          {t('Enter your password to confirm', 'Nhập mật khẩu để xác nhận')}
          <input type="password" required autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
        <ErrorText error={error} />
        <button className="danger" disabled={busy}>{t('Delete my account', 'Xoá tài khoản của tôi')}</button>
      </form>
    </section>
  );
}
