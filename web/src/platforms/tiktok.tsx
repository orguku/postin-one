import { useId } from 'react';
import { useT } from '../i18n';
import type { Editor, PlatformUI } from './types';
import {
  emptySettings,
  maxCaption,
  problem,
  toSend,
  copyTo,
  type CreatorInfo,
  type Problem,
  type TikTokSettings,
} from './tiktok.rules';

const musicUrl = 'https://www.tiktok.com/legal/page/global/music-usage-confirmation/en';
const brandedUrl = 'https://www.tiktok.com/legal/page/global/bc-policy/en';

function useProblemText() {
  const t = useT();
  return (code: Problem, creator: CreatorInfo): string =>
    ({
      too_long: t(
        `This account accepts videos up to ${creator.max_video_post_duration_sec} seconds.`,
        `Tài khoản này chỉ nhận video tối đa ${creator.max_video_post_duration_sec} giây.`
      ),
      mode: t('Choose how to send the video.', 'Chọn cách gửi video.'),
      privacy: t('Choose who can see this video.', 'Chọn ai được xem video này.'),
      caption: t(`The caption is longer than ${maxCaption} characters.`, `Nội dung dài quá ${maxCaption} ký tự.`),
      disclosure: t(
        'You need to indicate if your content promotes yourself, a third party, or both.',
        'Hãy cho biết nội dung quảng bá cho bạn, cho bên thứ ba, hay cả hai.'
      ),
      private_branded: t(
        'Branded content visibility cannot be set to private.',
        'Nội dung được tài trợ không thể để ở chế độ riêng tư.'
      ),
      consent: t('Agree to the statement above to continue.', 'Hãy đồng ý với nội dung phía trên để tiếp tục.'),
    })[code];
}

function Check({
  checked,
  onChange,
  disabled,
  title,
  note,
  toggle,
}: {
  checked: boolean;
  onChange: (value: boolean) => void;
  disabled?: boolean;
  title: string;
  note?: string;
  toggle?: boolean;
}) {
  return (
    <label className={`check${disabled ? ' disabled' : ''}${toggle ? ' toggle' : ''}`}>
      <input type="checkbox" checked={checked && !disabled} disabled={disabled} onChange={(e) => onChange(e.target.checked)} />
      <span>
        {title}
        {note && <small>{note}</small>}
      </span>
    </label>
  );
}

function Declaration({ branded }: { branded: boolean }) {
  const t = useT();
  return (
    <>
      {t("By posting, you agree to TikTok's ", 'Khi đăng, bạn đồng ý với ')}
      {branded && (
        <>
          <a href={brandedUrl} target="_blank" rel="noreferrer">
            Branded Content Policy
          </a>
          {t(' and ', ' và ')}
        </>
      )}
      <a href={musicUrl} target="_blank" rel="noreferrer">
        Music Usage Confirmation
      </a>
      {t('.', ' của TikTok.')}
    </>
  );
}

function usePrivacyNames(): Record<string, string> {
  const t = useT();
  return {
    PUBLIC_TO_EVERYONE: t('Everyone', 'Mọi người'),
    MUTUAL_FOLLOW_FRIENDS: t('Friends', 'Bạn bè'),
    FOLLOWER_OF_CREATOR: t('Followers', 'Người theo dõi'),
    SELF_ONLY: t('Only me', 'Chỉ mình tôi'),
  };
}

function Summary({ creator, value }: { creator: CreatorInfo; value: TikTokSettings }) {
  const t = useT();
  const privacyNames = usePrivacyNames();
  return (
    <>
      <b>{creator.creator_nickname}</b>
      {': '}
      {value.mode === 'inbox'
        ? t('to the TikTok inbox', 'gửi vào hộp thư TikTok')
        : `${t('direct post', 'đăng thẳng')}, ${t('visible to', 'người xem')}: ${privacyNames[value.privacy_level] ?? '—'}`}
      <small>
        <Declaration branded={value.mode === 'direct' && value.branded_content} />
      </small>
    </>
  );
}

function Fields({ creator, value, onChange }: Editor<CreatorInfo, TikTokSettings>) {
  const t = useT();
  const group = useId();
  const set = (change: Partial<TikTokSettings>) => onChange({ ...value, ...change });
  const privacyNames = usePrivacyNames();
  const turnedOff = t('Turned off in your TikTok settings', 'Đang tắt trong cài đặt TikTok của bạn');
  return (
    <>
      <div className="creator">
        {creator.creator_avatar_url && <img src={creator.creator_avatar_url} alt="" />}
        <div>
          {t('Posting to', 'Đăng lên')} <strong>{creator.creator_nickname}</strong>
          <small>@{creator.creator_username}</small>
        </div>
      </div>

      <fieldset>
        <legend>{t('How to send', 'Cách gửi')}</legend>
        {(
          [
            ['direct', t('Post directly to TikTok', 'Đăng thẳng lên TikTok')],
            ['inbox', t('Send to my TikTok inbox to finish in the app', 'Gửi vào hộp thư TikTok để tôi hoàn tất trong app')],
          ] as const
        ).map(([mode, label]) => (
          <label key={mode} className="check">
            <input type="radio" name={`mode-${group}`} checked={value.mode === mode} onChange={() => set({ mode, consent: false })} />
            <span>{label}</span>
          </label>
        ))}
        {value.mode === 'inbox' && (
          <p className="note">
            {t(
              'TikTok does not receive your caption or settings this way. Add them in the TikTok app, then publish.',
              'Với cách này TikTok không nhận nội dung và cài đặt. Hãy nhập trong app TikTok rồi đăng.'
            )}
          </p>
        )}
        {value.mode === 'inbox' && (
          <p className="note">
            {t(
              'When the calendar shows "Sent to inbox", TikTok has received the video. TikTok then sends the notification to your app itself, which can take from a few minutes to several hours.',
              'Khi lịch đăng báo "Đã vào hộp thư" là TikTok đã nhận video. Sau đó chính TikTok gửi thông báo tới app, có thể mất từ vài phút đến vài giờ.'
            )}
          </p>
        )}
      </fieldset>

      {value.mode === 'direct' && (
        <>
          <label className="field">
            {t('Who can view this video', 'Ai được xem video này')}
            <select value={creator.privacy_level_options.includes(value.privacy_level) ? value.privacy_level : ''} onChange={(e) => set({ privacy_level: e.target.value, consent: false })}>
              <option value="" disabled>
                {t('Select', 'Chọn')}
              </option>
              {creator.privacy_level_options.map((option) => {
                const blocked = option === 'SELF_ONLY' && value.branded_content;
                return (
                  <option key={option} value={option} disabled={blocked}>
                    {privacyNames[option] ?? option}
                    {blocked ? ` - ${t('not for branded content', 'không dùng cho nội dung tài trợ')}` : ''}
                  </option>
                );
              })}
            </select>
          </label>

          <fieldset>
            <legend>{t('Allow users to', 'Cho phép người xem')}</legend>
            <Check
              title={t('Comment', 'Bình luận')}
              checked={value.allow_comment}
              disabled={creator.comment_disabled}
              note={creator.comment_disabled ? turnedOff : undefined}
              onChange={(allow_comment) => set({ allow_comment, consent: false })}
            />
            <Check
              title="Duet"
              checked={value.allow_duet}
              disabled={creator.duet_disabled}
              note={creator.duet_disabled ? turnedOff : undefined}
              onChange={(allow_duet) => set({ allow_duet, consent: false })}
            />
            <Check
              title="Stitch"
              checked={value.allow_stitch}
              disabled={creator.stitch_disabled}
              note={creator.stitch_disabled ? turnedOff : undefined}
              onChange={(allow_stitch) => set({ allow_stitch, consent: false })}
            />
          </fieldset>

          <fieldset>
            <legend>{t('Content disclosure', 'Công bố nội dung')}</legend>
            <Check
              toggle
              title={t('Disclose video content', 'Công bố đây là nội dung quảng bá')}
              note={t(
                'Turn on if this video promotes goods or services in exchange for something of value. It can promote yourself, a third party, or both.',
                'Bật nếu video quảng bá hàng hoá hoặc dịch vụ để đổi lấy lợi ích. Có thể quảng bá cho bạn, bên thứ ba, hoặc cả hai.'
              )}
              checked={value.disclose}
              onChange={(disclose) => set({ disclose, your_brand: false, branded_content: false, consent: false })}
            />
            {value.disclose && (
              <div className="nested">
                <Check
                  title={t('Your brand', 'Thương hiệu của bạn')}
                  note={t('You are promoting yourself or your own business.', 'Bạn quảng bá cho bản thân hoặc doanh nghiệp của mình.')}
                  checked={value.your_brand}
                  onChange={(your_brand) => set({ your_brand, consent: false })}
                />
                <Check
                  title={t('Branded content', 'Nội dung được tài trợ')}
                  note={
                    value.privacy_level === 'SELF_ONLY'
                      ? t('Branded content visibility cannot be set to private.', 'Nội dung được tài trợ không thể để ở chế độ riêng tư.')
                      : t('You are promoting another brand or a third party.', 'Bạn quảng bá cho thương hiệu khác hoặc bên thứ ba.')
                  }
                  checked={value.branded_content}
                  disabled={value.privacy_level === 'SELF_ONLY'}
                  onChange={(branded_content) => set({ branded_content, consent: false })}
                />
                {(value.your_brand || value.branded_content) && (
                  <p className="note">
                    {value.branded_content
                      ? t('Your video will be labeled "Paid partnership".', 'Video sẽ được gắn nhãn "Paid partnership".')
                      : t('Your video will be labeled "Promotional content".', 'Video sẽ được gắn nhãn "Promotional content".')}
                  </p>
                )}
              </div>
            )}
          </fieldset>

          <Check
            title={t('This video was made with AI', 'Video này được tạo bằng AI')}
            checked={value.ai_generated}
            onChange={(ai_generated) => set({ ai_generated, consent: false })}
          />
        </>
      )}

      <label className="check consent">
        <input type="checkbox" checked={value.consent} onChange={(e) => set({ consent: e.target.checked })} />
        <span>
          <Declaration branded={value.mode === 'direct' && value.branded_content} />
        </span>
      </label>
      <p className="note">
        {t(
          'The video is sent to TikTok only at the time you choose. After that, TikTok may need a few minutes to process it before it appears.',
          'Video chỉ được gửi sang TikTok vào giờ bạn chọn. Sau đó TikTok có thể cần vài phút để xử lý trước khi video hiện ra.'
        )}
      </p>
    </>
  );
}

export const tiktok: PlatformUI<CreatorInfo, TikTokSettings> = {
  name: 'TikTok',
  maxCaption,
  empty: emptySettings,
  Fields,
  captionIgnored: (settings) => settings.mode === 'inbox',
  useBlocker: () => {
    const text = useProblemText();
    return (settings, creator, caption, duration) => {
      const code = problem(settings, creator, caption, duration);
      return code && text(code, creator);
    };
  },
  toSend,
  copy: copyTo,
  Summary,
  // agreement is given again every time a post is saved
  restore: (saved) => ({ ...emptySettings, ...(saved as Partial<TikTokSettings>), consent: false }),
  withoutConsent: (settings) => (settings.consent ? { ...settings, consent: false } : settings),
};
