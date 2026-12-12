import { useEffect } from 'react';
import { api, useApi, type Me } from './api';
import { LanguageSwitch, useT } from './i18n';
import { Account } from './pages/account';
import { Auth } from './pages/auth';
import { Calendar } from './pages/calendar';
import { Channels, Connect } from './pages/channels';
import { Composer } from './pages/composer';
import { Forgot, Reset, UnverifiedBanner, Verify } from './pages/email';
import { Library } from './pages/media';
import { Landing, Privacy, PublicPage, Terms } from './pages/public';
import { Link, navigate, usePath } from './router';
import { MiniMonth } from './mini.month';
import { Brand, SourceLink } from './ui';

export function App() {
  const address = usePath();
  const path = address.split('?')[0];
  const t = useT();
  // the English titles match the ones the server sends: internal/app/web.go
  const titles: Record<string, string> = {
    '/': t('PostIn.one - Schedule videos for TikTok, Facebook and YouTube', 'PostIn.one - Lên lịch video TikTok, Facebook và YouTube'),
    '/register': t('Create a free account - PostIn.one', 'Tạo tài khoản miễn phí - PostIn.one'),
    '/login': t('Sign in - PostIn.one', 'Đăng nhập - PostIn.one'),
    '/privacy': t('Privacy Policy - PostIn.one', 'Chính sách quyền riêng tư - PostIn.one'),
    '/terms': t('Terms of Service - PostIn.one', 'Điều khoản dịch vụ - PostIn.one'),
  };
  const title = titles[path] ?? 'PostIn.one';
  useEffect(() => {
    document.title = title;
  }, [title]);
  if (path === '/privacy') return <PublicPage><Privacy /></PublicPage>;
  if (path === '/terms') return <PublicPage><Terms /></PublicPage>;
  if (path === '/login' || path === '/register') return <Auth key={path} register={path === '/register'} />;
  if (path === '/forgot') return <Forgot />;
  if (path === '/reset') return <Reset key={location.hash} />;
  if (path === '/verify') return <Verify key={location.hash} />;
  if (path === '/connect') return <Connect key={location.hash} />;
  if (path === '/app' || path.startsWith('/app/')) return <SignedIn path={path} address={address} />;
  if (path === '/') return <PublicPage><Landing /></PublicPage>;
  return (
    <PublicPage>
      <article>
        <h1>{t('Page not found', 'Không tìm thấy trang')}</h1>
        <p><Link href="/">{t('Go to the home page', 'Về trang chủ')}</Link></p>
      </article>
    </PublicPage>
  );
}

function SignedIn({ path, address }: { path: string; address: string }) {
  const t = useT();
  const { data: me, error, reload } = useApi<Me>('/me', 30000);
  // storage use changes as the user moves between screens
  useEffect(reload, [path, reload]);
  const signedOut = error?.status === 401;
  useEffect(() => {
    if (signedOut) navigate('/login');
  }, [signedOut]);
  if (!me) return <p className="loading">{error && !signedOut ? error.message : '…'}</p>;

  const pages = [
    ['/app', t('Calendar', 'Lịch đăng')],
    ['/app/new', t('New post', 'Bài mới')],
    ['/app/media', t('Videos', 'Video')],
    ['/app/channels', t('Channels', 'Kênh')],
    ['/app/account', t('Account', 'Tài khoản')],
  ];
  return (
    <div className="shell">
      <aside>
        <Brand href="/app" />
        <nav>
          {pages.map(([href, label]) => (
            <Link key={href} href={href} aria-current={path === href ? 'page' : undefined}>
              {label}
            </Link>
          ))}
        </nav>
        <MiniMonth key={address} />
        <div className="aside-foot">
          <LanguageSwitch />
          <button
            className="ghost"
            onClick={() => api('/logout', 'POST').then(() => navigate('/login'))}
          >
            {t('Sign out', 'Đăng xuất')}
          </button>
          <SourceLink />
        </div>
      </aside>
      <main>
        {!me.verified && <UnverifiedBanner email={me.email} />}
        {path === '/app/new' ? (
          <Composer key={address} />
        ) : path === '/app/media' ? (
          <Library me={me} onChange={reload} />
        ) : path === '/app/channels' ? (
          <Channels />
        ) : path === '/app/account' ? (
          <Account me={me} />
        ) : (
          <Calendar key={address} />
        )}
      </main>
    </div>
  );
}
