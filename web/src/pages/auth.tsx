import { useEffect, useState, type FormEvent } from 'react';
import { api, useApi, type Me } from '../api';
import { LanguageSwitch, useT } from '../i18n';
import { Link, navigate } from '../router';
import { Brand, ErrorText, Sample } from '../ui';

export function Auth({ register }: { register: boolean }) {
  const t = useT();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [adult, setAdult] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  // a session that is still valid skips the form
  const { data: me } = useApi<Me>('/me');
  useEffect(() => {
    if (me) navigate('/app');
  }, [me]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      await api(register ? '/register' : '/login', 'POST', { email, password, is_adult: adult });
      navigate('/app');
    } catch (reason) {
      setError((reason as Error).message);
      setBusy(false);
    }
  };

  return (
    <div className="auth">
      <div className="auth-side">
        <Brand href="/" />
        <div>
          <h2>{t('Write your posts once. PostIn.one publishes them on time.', 'Soạn bài một lần. PostIn.one đăng đúng giờ.')}</h2>
          <Sample />
        </div>
        <nav>
          <Link href="/">{t('About', 'Giới thiệu')}</Link>
          <Link href="/terms">{t('Terms of Service', 'Điều khoản')}</Link>
          <Link href="/privacy">{t('Privacy Policy', 'Quyền riêng tư')}</Link>
        </nav>
      </div>
      <form onSubmit={submit}>
        <LanguageSwitch />
        <h1>{register ? t('Create account', 'Tạo tài khoản') : t('Sign in', 'Đăng nhập')}</h1>
        <label className="field">
          Email
          <input type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
        </label>
        <label className="field">
          {t('Password', 'Mật khẩu')}
          <input
            type="password"
            required
            minLength={register ? 8 : undefined}
            maxLength={72}
            autoComplete={register ? 'new-password' : 'current-password'}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>
        {register && (
          <label className="check">
            <input type="checkbox" required checked={adult} onChange={(e) => setAdult(e.target.checked)} />
            <span>
              {t('I am at least 18 and agree to the ', 'Tôi đủ 18 tuổi và đồng ý với ')}
              <Link href="/terms">{t('Terms of Service', 'Điều khoản')}</Link>
              {t(' and ', ' và ')}
              <Link href="/privacy">{t('Privacy Policy', 'Chính sách quyền riêng tư')}</Link>.
            </span>
          </label>
        )}
        <ErrorText error={error} />
        <button disabled={busy}>{register ? t('Create account', 'Tạo tài khoản') : t('Sign in', 'Đăng nhập')}</button>
        {register ? (
          <Link href="/login">{t('I already have an account', 'Tôi đã có tài khoản')}</Link>
        ) : (
          <>
            <Link href="/forgot">{t('Forgot your password?', 'Quên mật khẩu?')}</Link>
            <Link href="/register">{t('Create an account', 'Tạo tài khoản mới')}</Link>
          </>
        )}
      </form>
    </div>
  );
}
