import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';
import { api, ApiError, useApi, type Channel, type Media, type Post } from '../api';
import { useT } from '../i18n';
import { platforms } from '../platforms';
import type { PlatformUI } from '../platforms/types';
import { Link, navigate } from '../router';
import { ConfirmButton, ErrorText, megabytes, YouTubeMark } from '../ui';
import { UploadButton, useUpload } from './media';

const query = () => new URLSearchParams(location.search);

// /app/new?edit=ID changes a waiting post, ?copy=ID starts again from a post.
export function Composer() {
  const t = useT();
  const editing = query().get('edit');
  const source = editing ?? query().get('copy');
  const { data: post, error } = useApi<Post>(source ? `/posts/${Number(source)}` : null);
  if (source) {
    if (!post) return <ErrorText error={error && t('This post no longer exists.', 'Bài này không còn tồn tại.')} />;
    return <Form post={post} editing={!!editing} />;
  }
  return <Form editing={false} />;
}

// the value of a datetime-local input, in the browser's time zone
const localInput = (date: Date) => new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16);

// what a channel card knows once it has read the account's current options
type Report = { options: object; reason: string | null };

// One video, caption and time for every chosen channel. Settings stay separate:
// each account offers its own audiences and interactions. One post per channel.
function Form({ post, editing }: { post?: Post; editing: boolean }) {
  const t = useT();
  const { data: channels } = useApi<Channel[]>('/channels');
  const { data: media, reload: reloadMedia } = useApi<Media[]>('/media');
  const [chosen, setChosen] = useState<number[]>(post?.channel_id ? [post.channel_id] : []);
  const [mediaId, setMediaId] = useState(post?.media_id ?? 0);
  const [caption, setCaption] = useState(post?.caption ?? '');
  const [when, setWhen] = useState<'later' | 'now'>('later');
  const [time, setTime] = useState(editing && post ? localInput(new Date(post.publish_at)) : '');
  const [settings, setSettings] = useState<Record<number, any>>({});
  const [reports, setReports] = useState<Record<number, Report | undefined>>({});
  const [saved, setSaved] = useState<number[]>([]);
  // sent without a clear answer: the post may exist
  const [unsure, setUnsure] = useState<number[]>([]);
  const here = useRef(true);
  useEffect(() => {
    here.current = true;
    return () => void (here.current = false);
  }, []);
  const [failures, setFailures] = useState<Record<number, string>>({});
  const [opened, setOpened] = useState<number>();
  const [busy, setBusy] = useState(false);
  // one per channel for the life of the form, so a retry cannot post twice
  const requestIds = useRef<Record<number, string>>({});
  const uploader = useUpload((item) => (reloadMedia(), setMediaId(item.id)));
  const video = media?.find((m) => m.id === mediaId);

  const selected = chosen.flatMap((id) => {
    const channel = channels?.find((c) => c.id === id);
    const ui = channel && platforms[channel.platform];
    return ui ? [{ channel, ui, value: settings[id] ?? (editing && post ? ui.restore(post.settings) : ui.empty) }] : [];
  });
  const pending = selected.filter((s) => !saved.includes(s.channel.id));

  // the agreement was about one video and one text
  useEffect(() => {
    setSettings((all) =>
      Object.fromEntries(
        Object.entries(all).map(([id, value]) => {
          const platform = channels?.find((c) => c.id === Number(id))?.platform;
          return [id, platform ? platforms[platform].withoutConsent(value) : value];
        })
      )
    );
  }, [mediaId, caption]);

  const report = useCallback((id: number, next: Report | undefined) => {
    setReports((all) => {
      const old = all[id];
      return old?.options === next?.options && old?.reason === next?.reason ? all : { ...all, [id]: next };
    });
  }, []);

  const toggle = (id: number) => {
    if (chosen.includes(id)) {
      // choosing the channel again starts from nothing
      setSettings(({ [id]: _, ...rest }) => rest);
      setReports(({ [id]: _, ...rest }) => rest);
      setChosen(chosen.filter((c) => c !== id));
    } else {
      setChosen([...chosen, id]);
      if (!chosen.length) setOpened(id);
    }
  };

  const copyFrom = (sourceId: number) => {
    const source = selected.find((s) => s.channel.id === sourceId)!;
    setSettings((all) => {
      const next = { ...all };
      for (const target of pending) {
        const options = reports[target.channel.id]?.options;
        if (target.channel.id !== sourceId && target.channel.platform === source.channel.platform && options) {
          next[target.channel.id] = target.ui.copy(source.ui.toSend(source.value, reports[sourceId]!.options));
        }
      }
      return next;
    });
  };

  // the channels a copy from this one would change
  const targets = (sourceId: number) => {
    const source = selected.find((s) => s.channel.id === sourceId)!;
    return pending.filter((s) => s.channel.id !== sourceId && s.channel.platform === source.channel.platform && reports[s.channel.id]);
  };
  // once one channel has it, the others get the same video, text and time
  const locked = saved.length > 0;

  const waiting = pending.find((s) => !reports[s.channel.id] || reports[s.channel.id]!.reason);
  const reason = uploader.busy
    ? t('Wait for the upload to finish.', 'Đợi tải video xong.')
    : !mediaId
    ? t('Choose a video.', 'Hãy chọn video.')
    : !video
    ? t('Loading the video…', 'Đang tải video…')
    : !pending.length
    ? t('Choose at least one channel.', 'Hãy chọn ít nhất một kênh.')
    : waiting
    ? `${waiting.channel.name}: ${reports[waiting.channel.id]?.reason ?? t('reading account settings…', 'đang đọc cài đặt tài khoản…')}`
    : when === 'later' && !time
    ? t('Choose a date and time.', 'Hãy chọn ngày giờ.')
    : null;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (reason) return;
    setBusy(true);
    setFailures({});
    const publish_at = when === 'now' ? undefined : new Date(time).toISOString();
    const done = [...saved];
    const failed: Record<number, string> = {};
    // one after another: a channel that is refused does not undo the others
    const doubtful: number[] = [];
    for (const { channel, ui, value } of pending) {
      // the user left this screen: send nothing more
      if (!here.current) return;
      const body = {
        caption: ui.captionIgnored(value) ? '' : caption,
        settings: ui.toSend(value, reports[channel.id]!.options),
        publish_at,
      };
      try {
        if (editing && post) {
          await api(`/posts/${post.id}`, 'PUT', body);
        } else {
          const request_id = (requestIds.current[channel.id] ??= crypto.randomUUID());
          await api('/posts', 'POST', { ...body, request_id, channel_id: channel.id, media_id: mediaId });
        }
        done.push(channel.id);
        setSaved([...done]);
      } catch (problem) {
        failed[channel.id] = (problem as Error).message;
        // only a clear refusal proves that nothing was created
        const refused = problem instanceof ApiError && problem.status < 500 && problem.status !== 409;
        if (!refused) doubtful.push(channel.id);
      }
    }
    if (!here.current) return;
    if (!Object.keys(failed).length) return navigate('/app');
    setUnsure((old) => [...new Set([...old.filter((id) => !done.includes(id)), ...doubtful])]);
    setFailures(failed);
    setOpened(Number(Object.keys(failed)[0]));
    setBusy(false);
  };

  const captionLimit = selected.length ? Math.min(...selected.map((s) => s.ui.maxCaption)) : null;
  const captionSent = !selected.length || selected.some((s) => !s.ui.captionIgnored(s.value));

  return (
    <section>
      <h1>{editing ? t('Edit post', 'Sửa bài') : t('New post', 'Bài mới')}</h1>
      <div className="composer">
        <form onSubmit={submit}>
          <fieldset className="plain" disabled={busy}>
          <fieldset>
            <legend>
              {t('Channels', 'Kênh đăng')}
              {chosen.length > 1 && ` (${chosen.length})`}
            </legend>
            {!editing && (channels?.length ?? 0) > 1 && (
              <button
                type="button"
                className="ghost small"
                disabled={saved.length > 0}
                onClick={() => {
                  const all = [...chosen, ...channels!.map((c) => c.id).filter((id) => !chosen.includes(id))];
                  setChosen(all);
                  setOpened((current) => current ?? all[0]);
                }}
              >
                {t('Select all', 'Chọn tất cả')}
              </button>
            )}
            <div className="picks">
              {channels?.map((c) => (
                <label key={c.id} className={chosen.includes(c.id) ? 'pick on' : 'pick'}>
                  <input type="checkbox" checked={chosen.includes(c.id)} disabled={editing || saved.includes(c.id) || unsure.includes(c.id)} onChange={() => toggle(c.id)} />
                  {c.avatar && <img className="avatar" src={c.avatar} alt="" />}
                  <span>
                    <b>{c.name}</b>
                    <small>{platforms[c.platform]?.name ?? c.platform}</small>
                  </span>
                </label>
              ))}
            </div>
            {channels?.length === 0 && <Link href="/app/channels">{t('Connect a channel first', 'Hãy kết nối kênh trước')}</Link>}
          </fieldset>

          <label className="field">
            Video
            <select value={mediaId} disabled={editing || locked} onChange={(e) => setMediaId(Number(e.target.value))}>
              <option value={0} disabled>
                {t('Select', 'Chọn')}
              </option>
              {media?.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name} ({Math.round(m.duration)}s, {megabytes(m.size)})
                </option>
              ))}
            </select>
          </label>
          {!editing && !locked && <UploadButton {...uploader} />}
          <ErrorText error={uploader.error} />

          <label className="field">
            {t('Caption and hashtags', 'Nội dung và hashtag')}
            <textarea rows={5} value={caption} readOnly={locked} onChange={(e) => setCaption(e.target.value)} />
            {captionLimit && (
              <small>
                {caption.length} / {captionLimit}
              </small>
            )}
          </label>

          {selected.length > 1 && (
            <p className="note">
              {t('Each account has its own settings. Set up one, then copy it to the others.', 'Mỗi tài khoản có cài đặt riêng. Thiết lập một kênh rồi sao chép sang các kênh còn lại.')}
            </p>
          )}
          {selected.map(({ channel, ui, value }) => (
            <ChannelCard
              key={channel.id}
              channel={channel}
              ui={ui}
              value={value}
              onChange={(next) => setSettings((all) => ({ ...all, [channel.id]: next }))}
              onReport={report}
              duration={video?.duration ?? 0}
              caption={caption}
              single={selected.length === 1}
              open={selected.length === 1 || opened === channel.id}
              onToggle={() => setOpened(opened === channel.id ? undefined : channel.id)}
              saved={saved.includes(channel.id)}
              failure={failures[channel.id]}
              copyCount={reports[channel.id] ? targets(channel.id).length : 0}
              overwrites={reports[channel.id] ? targets(channel.id).some((s) => JSON.stringify(s.value) !== JSON.stringify(s.ui.empty)) : false}
              onCopy={() => copyFrom(channel.id)}
            />
          ))}

          <fieldset disabled={locked}>
            <legend>{t('When', 'Thời điểm')}</legend>
            <label className="check">
              <input type="radio" name="when" checked={when === 'later'} onChange={() => setWhen('later')} />
              <span>{t('Schedule', 'Hẹn giờ')}</span>
            </label>
            {when === 'later' && (
              <input type="datetime-local" aria-label={t('Date and time', 'Ngày giờ')} min={localInput(new Date())} value={time} onChange={(e) => setTime(e.target.value)} />
            )}
            <label className="check">
              <input type="radio" name="when" checked={when === 'now'} onChange={() => setWhen('now')} />
              <span>{t('Post now', 'Đăng ngay')}</span>
            </label>
          </fieldset>

          {Object.keys(failures).length > 0 && (
            <>
              {unsure.length > 0 && (
                <ErrorText
                  error={t(
                    'For some channels we got no clear answer, so the post may already exist. Check the calendar before you send again from a new form or reload this page.',
                    'Một số kênh không có phản hồi rõ ràng, nên bài có thể đã được lưu. Hãy kiểm tra lịch đăng trước khi soạn lại ở form mới hoặc tải lại trang.'
                  )}
                />
              )}
              {saved.length > 0 ? (
                <ErrorText
                  error={t(
                    `Saved for ${saved.length} channel(s), they are on the calendar. The video, text and time are now fixed. To change them, edit or cancel those posts from the calendar.`,
                    `Đã lưu cho ${saved.length} kênh, đã có trên lịch. Video, nội dung và giờ đăng đã được khoá. Muốn đổi, hãy sửa hoặc huỷ các bài đó trên lịch.`
                  )}
                />
              ) : (
                unsure.length === 0 && <ErrorText error={t('Nothing was saved. Check the channels above.', 'Chưa lưu được kênh nào. Hãy kiểm tra các kênh phía trên.')} />
              )}
            </>
          )}
          {/* folded cards must not hide what is about to be agreed to and sent */}
          {pending.length > 1 && !reason && (
            <ul className="summary">
              {pending.map(({ channel, ui, value }) => (
                <li key={channel.id}>
                  <ui.Summary creator={reports[channel.id]!.options} value={value} />
                </li>
              ))}
            </ul>
          )}
          <button disabled={busy || !!reason} title={reason ?? undefined}>
            {editing
              ? t('Save changes', 'Lưu thay đổi')
              : (when === 'now' ? t('Post now', 'Đăng ngay') : t('Schedule post', 'Lên lịch')) +
                (pending.length > 1 ? t(` to ${pending.length} channels`, ` cho ${pending.length} kênh`) : '')}
          </button>
          {reason && <p className="note">{reason}</p>}
          </fieldset>
        </form>

        <div className="preview">
          <h2>{t('Preview', 'Xem trước')}</h2>
          {video ? (
            <div className="phone">
              <video key={video.id} src={`/api/media/${video.id}/file`} controls playsInline />
              <p>
                <strong>{selected.map((s) => s.channel.name).join(', ')}</strong>
                {captionSent ? caption : <em>{t('The caption is not sent this way.', 'Cách gửi này không kèm nội dung.')}</em>}
              </p>
            </div>
          ) : (
            <div className="phone placeholder">{t('Choose a video to see it here.', 'Chọn video để xem tại đây.')}</div>
          )}
        </div>
      </div>
    </section>
  );
}

// Mounted per channel. It stays mounted while folded, so its account options
// and the reason it is not ready stay current.
function ChannelCard(props: {
  channel: Channel;
  ui: PlatformUI;
  value: any;
  onChange: (value: any) => void;
  onReport: (id: number, report: Report | undefined) => void;
  duration: number;
  caption: string;
  single: boolean;
  open: boolean;
  onToggle: () => void;
  saved: boolean;
  failure?: string;
  copyCount: number;
  overwrites: boolean;
  onCopy: () => void;
}) {
  const { channel, ui, value, onChange, onReport, duration, caption, single, open, onToggle, saved, failure, copyCount, overwrites, onCopy } = props;
  const t = useT();
  // asked again every time the form opens, as the account may have changed
  const { data: options, error, reload } = useApi<object>(`/channels/${channel.id}/options`);
  const blocker = ui.useBlocker();
  const problem = options && !error ? blocker(value, options, caption, duration) : null;
  const [copied, setCopied] = useState(0);
  // copying needs something chosen on this card
  const canCopy = copyCount > 0 && JSON.stringify(value) !== JSON.stringify(ui.empty);
  const copy = () => (setCopied(copyCount), onCopy());

  useEffect(() => {
    onReport(channel.id, options && !error ? { options, reason: problem } : undefined);
  }, [channel.id, options, error, problem, onReport]);
  // a refusal may come from account settings that changed meanwhile
  useEffect(() => {
    if (failure) reload();
  }, [failure, reload]);

  const state = saved
    ? ['ok', t('Saved', 'Đã lưu')]
    : failure || error
    ? ['bad', t('Needs attention', 'Cần xem lại')]
    : options && !problem
    ? ['ok', t('Ready', 'Sẵn sàng')]
    : ['', t('Not set up', 'Chưa xong')];

  return (
    <div className={open && !saved ? 'channel-card open' : 'channel-card'}>
      {!single && (
        <button type="button" className="channel-head" aria-expanded={open && !saved} disabled={saved} onClick={onToggle}>
          <span className="grow">
            <b>{channel.name}</b>
            <small>
              {channel.platform === 'youtube' && <YouTubeMark channelId={channel.account_id} />}
              {ui.name}
            </small>
          </span>
          <em className={state[0]}>{state[1]}</em>
        </button>
      )}
      <div className="channel-body" hidden={!open || saved}>
        <ErrorText error={failure} />
        {error ? (
          <>
            <ErrorText error={error} />
            <p>{t('This account cannot post right now. Try again later or reconnect the channel.', 'Tài khoản này chưa đăng được lúc này. Hãy thử lại sau hoặc kết nối lại kênh.')}</p>
            <button type="button" className="ghost" onClick={reload}>
              {t('Try again', 'Thử lại')}
            </button>
          </>
        ) : !options ? (
          <p>{t('Reading your account settings…', 'Đang đọc cài đặt tài khoản…')}</p>
        ) : (
          <>
            <ui.Fields creator={options} value={value} onChange={(next) => (setCopied(0), onChange(next))} />
            {canCopy && (
              <div className="copy">
                {overwrites ? (
                  <ConfirmButton
                    label={t(`Copy to the other ${ui.name} channels`, `Sao chép sang các kênh ${ui.name} khác`)}
                    confirm={t('Their current settings will be replaced.', 'Cài đặt đang có của các kênh đó sẽ bị thay.')}
                    onConfirm={copy}
                  />
                ) : (
                  <button type="button" className="ghost" onClick={copy}>
                    {t(`Copy to the other ${ui.name} channels`, `Sao chép sang các kênh ${ui.name} khác`)}
                  </button>
                )}
                <small>
                  {t(
                    'Copies how to send and the content labels. TikTok requires you to pick the audience, interactions and agreement on each account.',
                    'Sao chép cách gửi và phần công bố nội dung. TikTok yêu cầu bạn tự chọn người xem, quyền tương tác và đồng ý cho từng tài khoản.'
                  )}
                </small>
                {copied > 0 && (
                  <p className="success" role="status">
                    {t(`Copied to ${copied} channel(s). Finish each one.`, `Đã sao chép sang ${copied} kênh. Hãy hoàn tất từng kênh.`)}
                  </p>
                )}
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
}
