// Screens reached from a mailed link, and the request that sends one.
import { useState, type FormEvent, type ReactNode } from 'react';
import { api, useApi } from '../api';
import { LanguageSwitch, useT } from '../i18n';
import { Link } from '../router';
import { Brand, ErrorText } from '../ui';

// the code follows "#", so it never reaches server logs
const linkToken = () => new URLSearchParams(location.hash.slice(1)).get('token') ?? '';

export function Card({ title, children }: { title: string; children: ReactNode }) {
  const t = useT();
  return (
    <div className="card">
      <div className="card-top">
        <Brand href="/" />
        <LanguageSwitch />
      </div>
      <h1>{title}</h1>
      {children}
      <Link href="/app">{t('Back to PostIn.one', 'Về PostIn.one')}</Link>
    </div>
  );
}

function useSubmit(path: string) {
  const [state, setState] = useState<'idle' | 'busy' | 'done'>('idle');
  const [error, setError] = useState('');
  const submit = (body: unknown) => {
    setState('busy');
    setError('');
    api(path, 'POST', body).then(
      () => setState('done'),
      (reason) => (setError(reason.message), setState('idle'))
    );
  };
  return { state, error, submit };
}

export function Forgot() {
  const t = useT();
  const [email, setEmail] = useState('');
  const { state, error, submit } = useSubmit('/password/forgot');
  return (
    <Card title={t('Reset your password', 'Đặt lại mật khẩu')}>
      {state === 'done' ? (
        <p className="success">
          {t('If this address has an account, we sent it a link. It works for one hour.', 'Nếu địa chỉ này có tài khoản, chúng tôi đã gửi link. Link dùng được trong một giờ.')}
        </p>
      ) : (
        <form onSubmit={(e: FormEvent) => (e.preventDefault(), submit({ email }))}>
          <label className="field">
            Email
            <input type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </label>
          <ErrorText error={error} />
          <button disabled={state === 'busy'}>{t('Send the link', 'Gửi link')}</button>
        </form>
      )}
    </Card>
  );
}

export function Reset() {
  const t = useT();
  const [password, setPassword] = useState('');
  const { state, error, submit } = useSubmit('/password/reset');
  return (
    <Card title={t('Set a new password', 'Đặt mật khẩu mới')}>
      {state === 'done' ? (
        <p className="success">
          {t('Password changed. Every device was signed out. ', 'Đã đổi mật khẩu. Mọi thiết bị đã bị đăng xuất. ')}
          <Link href="/login">{t('Sign in', 'Đăng nhập')}</Link>
        </p>
      ) : (
        <form onSubmit={(e: FormEvent) => (e.preventDefault(), submit({ token: linkToken(), password }))}>
          <label className="field">
            {t('New password', 'Mật khẩu mới')}
            <input type="password" required minLength={8} maxLength={72} autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </label>
          <ErrorText error={error} />
          <button disabled={state === 'busy'}>{t('Save password', 'Lưu mật khẩu')}</button>
        </form>
      )}
    </Card>
  );
}

export function Verify() {
  const t = useT();
  const { state, error, submit } = useSubmit('/email/verify');
  const { error: session } = useApi('/me');
  return (
    <Card title={t('Confirm your email', 'Xác minh email')}>
      {state === 'done' ? (
        <p className="success">{t('Your email is confirmed.', 'Email đã được xác minh.')}</p>
      ) : session?.status === 401 ? (
        <p>
          {t('Sign in to the account you created, then open the link in the email again. ', 'Hãy đăng nhập tài khoản bạn đã tạo, rồi mở lại link trong email. ')}
          <Link href="/login">{t('Sign in', 'Đăng nhập')}</Link>
          <br />
          {t('Did not create it? Use ', 'Không phải bạn tạo? Dùng ')}
          <Link href="/forgot">{t('Forgot your password', 'Quên mật khẩu')}</Link>.
        </p>
      ) : (
        <>
          <ErrorText error={error} />
          {/* a button, so that mail scanners opening the link confirm nothing */}
          <button disabled={state === 'busy'} onClick={() => submit({ token: linkToken() })}>
            {t('Confirm my email', 'Xác minh email của tôi')}
          </button>
        </>
      )}
    </Card>
  );
}

export function UnverifiedBanner({ email }: { email: string }) {
  const t = useT();
  const { state, error, submit } = useSubmit('/email/resend');
  return (
    <div className="banner" role="status">
      <span className="grow">
        {t(`Confirm ${email} to connect channels, upload and schedule. Accounts that are not confirmed are deleted after 48 hours.`, `Hãy xác minh ${email} để kết nối kênh, tải video và lên lịch. Tài khoản không xác minh sẽ bị xoá sau 48 giờ.`)}
      </span>
      {state === 'done' ? (
        <span>{t('Sent. Check your mailbox.', 'Đã gửi. Hãy kiểm tra hộp thư.')}</span>
      ) : (
        <button className="ghost" disabled={state === 'busy'} onClick={() => submit({})}>
          {t('Send again', 'Gửi lại')}
        </button>
      )}
      <ErrorText error={error} />
    </div>
  );
}
