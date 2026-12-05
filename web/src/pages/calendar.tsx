import { useState } from 'react';
import { api, useApi, type Channel, type Post } from '../api';
import { addDays, dayKey, monday, parseDay } from '../dates';
import { useT } from '../i18n';
import { platforms } from '../platforms';
import { Link, navigate } from '../router';
import { ConfirmButton, ErrorText, Thumb, YouTubeMark, useLocale, useStatusName } from '../ui';

type View = 'timeline' | 'week' | 'month';

// how far the timeline looks back and ahead
const pastDays = 30;
const futureDays = 90;

export function Calendar() {
  const t = useT();
  const locale = useLocale();
  const chosen = parseDay(new URLSearchParams(location.search).get('day'));
  const [view, setView] = useState<View>('timeline');
  const [anchor, setAnchor] = useState(() => chosen ?? new Date());
  const [selected, setSelected] = useState<number>();
  const [problem, setProblem] = useState('');
  // kept in the address so a reload shows the same platform
  const [only, setOnly] = useState(() => new URLSearchParams(location.search).get('platform') ?? '');
  const pick = (value: string) => {
    const query = new URLSearchParams(location.search);
    if (value) query.set('platform', value);
    else query.delete('platform');
    history.replaceState(null, '', `${location.pathname}${query.size ? `?${query}` : ''}`);
    setOnly(value);
    setSelected(undefined);
  };
  const now = new Date();

  const firstOfMonth = new Date(anchor.getFullYear(), anchor.getMonth(), 1);
  const lastOfMonth = new Date(anchor.getFullYear(), anchor.getMonth() + 1, 0);
  const start = chosen && view === 'timeline' ? chosen
    : view === 'timeline' ? addDays(now, -pastDays)
    : monday(view === 'week' ? anchor : firstOfMonth);
  const end = chosen && view === 'timeline' ? addDays(chosen, 1)
    : view === 'timeline' ? addDays(now, futureDays)
    : addDays(view === 'week' ? start : monday(lastOfMonth), 7);

  const { data: all, error, reload } = useApi<Post[]>(`/posts?from=${start.toISOString()}&to=${end.toISOString()}`, 10000);
  const { data: channels } = useApi<Channel[]>('/channels');
  const find = (id: number | null) => channels?.find((c) => c.id === id);
  const channel = (id: number | null) => {
    const found = find(id);
    return found ? `${platforms[found.platform]?.name ?? found.platform} · ${found.name}` : t('Removed channel', 'Kênh đã gỡ');
  };
  // posts of a removed channel have no platform left, so they show under All only
  const posts = only ? all?.filter((p) => find(p.channel_id)?.platform === only) : all;
  const connected = [...new Set([...(channels ?? []).map((c) => c.platform), ...(only ? [only] : [])])];
  const post = posts?.find((p) => p.id === selected);
  const move = (step: number) =>
    setAnchor(view === 'week' ? addDays(anchor, 7 * step) : new Date(anchor.getFullYear(), anchor.getMonth() + step, 1));
  const date = (d: Date, options: Intl.DateTimeFormatOptions) => d.toLocaleDateString(locale, options);
  const waiting = posts?.filter((p) => p.status === 'scheduled' || p.status === 'publishing').length ?? 0;

  const title =
    view === 'month' ? date(anchor, { month: 'long', year: 'numeric' })
    : view === 'week' ? `${date(start, { day: 'numeric', month: 'short' })} – ${date(addDays(end, -1), { day: 'numeric', month: 'short', year: 'numeric' })}`
    : chosen && dayKey(chosen) !== dayKey(now) ? date(chosen, { weekday: 'long', day: 'numeric', month: 'long' })
    : `${t('Today', 'Hôm nay')}, ${date(now, { day: 'numeric', month: 'long' })}`;

  const choose = (id: number) => (setSelected(selected === id ? undefined : id), setProblem(''));

  const detail = post && (
    <div className="detail" key={post.id}>
      <div className="grow">
        <strong>
          {new Date(post.publish_at).toLocaleString(locale, { dateStyle: 'medium', timeStyle: 'short' })} · {channel(post.channel_id)}
          {find(post.channel_id)?.platform === 'youtube' && <YouTubeMark channelId={find(post.channel_id)!.account_id} />}
        </strong>
        <p>{post.caption || t('No caption', 'Không có nội dung')}</p>
        {post.reason && <ErrorText error={post.reason} />}
        <ErrorText error={problem} />
      </div>
      <div className="actions">
        {post.status === 'scheduled' && <Link className="button" href={`/app/new?edit=${post.id}`}>{t('Edit', 'Sửa')}</Link>}
        {(post.status === 'failed' || post.status === 'canceled') && (
          <Link className="button" href={`/app/new?copy=${post.id}`}>{t('Post again', 'Đăng lại')}</Link>
        )}
        {(post.status === 'scheduled' || post.status === 'publishing') && (
          <ConfirmButton
            label={t('Cancel post', 'Huỷ bài')}
            confirm={t('This post will not be published.', 'Bài này sẽ không được đăng.')}
            onConfirm={() => api(`/posts/${post.id}`, 'DELETE').then(reload, (reason) => setProblem(reason.message))}
          />
        )}
        <button className="ghost" onClick={() => setSelected(undefined)}>{t('Close', 'Đóng')}</button>
      </div>
    </div>
  );

  return (
    <section>
      <header className="page-head">
        <div className="grow">
          <h1>{title}</h1>
          <p>
            {view !== 'timeline' ? null : waiting
              ? t(`${waiting} waiting to be posted`, `${waiting} bài đang chờ đăng`)
              : t('Nothing is waiting', 'Không có bài đang chờ')}
          </p>
        </div>
        <Link className="button big" href="/app/new">{t('New post', 'Soạn bài')}</Link>
      </header>

      <div className="toolbar">
        <div className="segments">
          {(['timeline', 'week', 'month'] as const).map((value) => (
            <button key={value} aria-pressed={view === value} onClick={() => (setView(value), setSelected(undefined))}>
              {{ timeline: t('Timeline', 'Dòng thời gian'), week: t('Week', 'Tuần'), month: t('Month', 'Tháng') }[value]}
            </button>
          ))}
        </div>
        {view !== 'timeline' && (
          <>
            <button className="ghost" aria-label={t('Previous', 'Trước')} onClick={() => move(-1)}>‹</button>
            <button className="ghost" onClick={() => setAnchor(new Date())}>{t('Today', 'Hôm nay')}</button>
            <button className="ghost" aria-label={t('Next', 'Sau')} onClick={() => move(1)}>›</button>
          </>
        )}
        {connected.length > 1 && (
          <div className="segments">
            {['', ...connected].map((value) => (
              <button key={value} aria-pressed={only === value} onClick={() => pick(value)}>
                {value ? platforms[value]?.name ?? value : t('All', 'Tất cả')}
              </button>
            ))}
          </div>
        )}
        {view === 'timeline' && chosen && (
          <button className="ghost" onClick={() => navigate(only ? `/app?platform=${only}` : '/app')}>{t('Show all days', 'Xem tất cả ngày')}</button>
        )}
      </div>
      <ErrorText error={error} />

      {view === 'timeline' ? (
        posts && <Timeline posts={posts} selected={selected} choose={choose} detail={detail} channel={channel} find={find} />
      ) : (
        <>
          {detail}
          <Grid view={view} start={start} end={end} month={anchor.getMonth()} posts={posts ?? []} choose={choose} channel={channel} find={find} />
        </>
      )}
      {posts?.length === 0 && (
        <div className="empty-state">
          <b>{t('No posts here yet', 'Chưa có bài nào ở đây')}</b>
          <p>{t('Upload a video and pick a time. It will show up on this page.', 'Tải một video và chọn giờ đăng. Bài sẽ hiện ở trang này.')}</p>
          <Link className="button" href="/app/new">{t('Schedule a video', 'Lên lịch một video')}</Link>
        </div>
      )}
    </section>
  );
}

type Shared = { choose: (id: number) => void; channel: (id: number | null) => string };

// a YouTube video is known by its title; the caption becomes its description
const headline = (post: Post) => (typeof post.settings?.title === 'string' && post.settings.title) || post.caption;

// Today first, then the days ahead, then what is behind, newest first.
function Timeline({ posts, selected, choose, detail, channel, find }: Shared & {
  posts: Post[]; selected?: number; detail: React.ReactNode; find: (id: number | null) => Channel | undefined;
}) {
  const t = useT();
  const locale = useLocale();
  const statusName = useStatusName();
  const today = dayKey(new Date());
  const days = new Map<string, Post[]>();
  for (const post of posts) {
    const key = dayKey(new Date(post.publish_at));
    days.set(key, [...(days.get(key) ?? []), post]);
  }
  const keys = [...days.keys()];
  const ordered = [...keys.filter((k) => k >= today).sort(), ...keys.filter((k) => k < today).sort().reverse()];
  const next = posts.find((p) => p.status === 'scheduled')?.id;
  const label = (key: string) => {
    if (key === today) return t('Today', 'Hôm nay');
    if (key === dayKey(addDays(new Date(), 1))) return t('Tomorrow', 'Ngày mai');
    return parseDay(key)!.toLocaleDateString(locale, { weekday: 'long', day: 'numeric', month: 'long' });
  };

  return (
    <div className="timeline">
      {ordered.map((key) => (
        <div key={key}>
          <h2>{label(key)}</h2>
          <ol>
            {days.get(key)!.map((post) => (
              <li key={post.id} className={`${post.status}${post.id === next ? ' next' : ''}`}>
                <time>{new Date(post.publish_at).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' })}</time>
                <span className="dot" />
                <div className="grow">
                  <button className="entry" aria-expanded={selected === post.id} onClick={() => choose(post.id)}>
                    <Thumb mediaId={post.media_id} platform={find(post.channel_id)?.platform} />
                    <span className="grow">
                      <b>{headline(post) || t('No caption', 'Không có nội dung')}</b>
                      <small>
                        {find(post.channel_id) ? (
                          <>
                            <span className={`platform ${find(post.channel_id)!.platform}`}>{platforms[find(post.channel_id)!.platform]?.name}</span>
                            {find(post.channel_id)!.name}
                          </>
                        ) : channel(post.channel_id)}
                      </small>
                    </span>
                    <em>{statusName(post.status, find(post.channel_id)?.platform)}</em>
                  </button>
                  {selected === post.id && detail}
                </div>
              </li>
            ))}
          </ol>
        </div>
      ))}
    </div>
  );
}

function Grid({ view, start, end, month, posts, choose, channel, find }: Shared & {
  view: View; start: Date; end: Date; month: number; posts: Post[]; find: (id: number | null) => Channel | undefined;
}) {
  const locale = useLocale();
  const statusName = useStatusName();
  const days: Date[] = [];
  for (let day = start; day < end; day = addDays(day, 1)) days.push(day);
  const today = dayKey(new Date());
  return (
    <div className={`calendar ${view}`}>
      {days.map((day) => {
        const items = posts.filter((p) => dayKey(new Date(p.publish_at)) === dayKey(day));
        const outside = view === 'month' && day.getMonth() !== month;
        return (
          <div key={dayKey(day)} className={`day${outside ? ' outside' : ''}${items.length ? '' : ' free'}`}>
            <div className={dayKey(day) === today ? 'date today' : 'date'}>
              <span>{day.toLocaleDateString(locale, { weekday: 'short' })}</span>
              <b>{day.getDate()}</b>
            </div>
            {items.map((item) => (
              <button key={item.id} className={`chip ${item.status}`} onClick={() => choose(item.id)}>
                <b>{new Date(item.publish_at).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' })}</b>
                <span>{headline(item) || channel(item.channel_id)}</span>
                <small>{statusName(item.status, find(item.channel_id)?.platform)}</small>
              </button>
            ))}
          </div>
        );
      })}
    </div>
  );
}
