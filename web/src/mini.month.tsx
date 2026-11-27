// The small month in the sidebar: a dot marks a day with posts, and choosing a
// day shows only that day on the calendar.
import { useState } from 'react';
import { useApi, type Post } from './api';
import { addDays, dayKey, monday, parseDay } from './dates';
import { useT } from './i18n';
import { Link } from './router';
import { useLocale } from './ui';

export function MiniMonth() {
  const t = useT();
  const locale = useLocale();
  const chosen = parseDay(new URLSearchParams(location.search).get('day'));
  const [month, setMonth] = useState(() => chosen ?? new Date());
  const first = new Date(month.getFullYear(), month.getMonth(), 1);
  const next = new Date(month.getFullYear(), month.getMonth() + 1, 1);
  const { data: posts } = useApi<Post[]>(`/posts?from=${first.toISOString()}&to=${next.toISOString()}`, 30000);
  const busy = new Set(posts?.filter((p) => p.status !== 'canceled').map((p) => dayKey(new Date(p.publish_at))));
  const days: Date[] = [];
  for (let day = monday(first); day < next; day = addDays(day, 1)) days.push(day);
  const today = dayKey(new Date());

  return (
    <div className="mini">
      <div className="mini-head">
        <button aria-label={t('Previous month', 'Tháng trước')} onClick={() => setMonth(new Date(month.getFullYear(), month.getMonth() - 1, 1))}>‹</button>
        <b>{month.toLocaleDateString(locale, { month: 'long', year: 'numeric' })}</b>
        <button aria-label={t('Next month', 'Tháng sau')} onClick={() => setMonth(next)}>›</button>
      </div>
      <div className="mini-grid">
        {days.map((day) => {
          const key = dayKey(day);
          if (day.getMonth() !== month.getMonth()) return <span key={key} />;
          const selected = chosen ? key === dayKey(chosen) : key === today;
          return (
            <Link
              key={key}
              href={`/app?day=${key}`}
              className={`${selected ? 'selected' : ''}${busy.has(key) ? ' busy' : ''}`}
              aria-label={day.toLocaleDateString(locale, { dateStyle: 'full' })}
            >
              {day.getDate()}
            </Link>
          );
        })}
      </div>
    </div>
  );
}
