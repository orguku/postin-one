import { useId } from 'react';
import { useT } from '../i18n';
import { YouTubeMark } from '../ui';
import {
  copyYouTube,
  emptyYouTube,
  maxDescription,
  maxTitle,
  youtubeProblem,
  type YouTubeProblem,
  type YouTubeSettings,
} from './youtube.rules';
import type { Editor, PlatformUI } from './types';

type Channel = { name: string; id?: string };

function usePrivacyNames(): Record<string, string> {
  const t = useT();
  return { public: t('Public', 'Công khai'), unlisted: t('Unlisted', 'Không công khai'), private: t('Private', 'Riêng tư') };
}

// The statement YouTube requires wherever an upload is confirmed.
function Certification() {
  const t = useT();
  const link = (href: string, text: string) => (
    <a href={href} target="_blank" rel="noreferrer">
      {text}
    </a>
  );
  return (
    <>
      {t("By uploading, you certify that the content you are uploading complies with the ", 'Khi tải lên, bạn cam đoan nội dung tuân thủ ')}
      {link('https://www.youtube.com/t/terms', t('YouTube Terms of Service', 'Điều khoản dịch vụ YouTube'))}
      {t(' (including the ', ' (gồm cả ')}
      {link('https://www.youtube.com/howyoutubeworks/policies/community-guidelines/', t('YouTube Community Guidelines', 'Nguyên tắc cộng đồng YouTube'))}
      {t("). Please be sure not to violate others' copyright or privacy rights.", '). Không vi phạm bản quyền hoặc quyền riêng tư của người khác.')}
    </>
  );
}

function Fields({ creator, value, onChange }: Editor<Channel, YouTubeSettings>) {
  const t = useT();
  const group = useId();
  const privacyNames = usePrivacyNames();
  const set = (change: Partial<YouTubeSettings>) => onChange({ ...value, ...change });
  return (
    <>
      <div className="creator">
        <div>
          {t('Uploading to', 'Tải lên kênh')} <strong>{creator.name}</strong> <YouTubeMark channelId={creator.id} />
        </div>
      </div>
      <label className="field">
        {t('Title', 'Tiêu đề')}
        <input value={value.title} onChange={(e) => set({ title: e.target.value, consent: false })} />
        <small>
          {[...value.title].length} / {maxTitle}
        </small>
      </label>
      <p className="note">{t('The caption above is used as the video description.', 'Nội dung phía trên được dùng làm mô tả video.')}</p>
      <label className="field">
        {t('Who can see this video', 'Ai được xem video này')}
        <select value={value.privacy} onChange={(e) => set({ privacy: e.target.value as YouTubeSettings['privacy'], consent: false })}>
          <option value="" disabled>
            {t('Select', 'Chọn')}
          </option>
          {Object.entries(privacyNames).map(([option, name]) => (
            <option key={option} value={option}>
              {name}
            </option>
          ))}
        </select>
      </label>
      <fieldset>
        <legend>{t('Is this video made for kids?', 'Video này có dành cho trẻ em không?')}</legend>
        {(
          [
            ['yes', t('Yes, it is made for kids', 'Có, dành cho trẻ em')],
            ['no', t('No, it is not made for kids', 'Không dành cho trẻ em')],
          ] as const
        ).map(([answer, label]) => (
          <label key={answer} className="check">
            <input type="radio" name={`kids-${group}`} checked={value.made_for_kids === answer} onChange={() => set({ made_for_kids: answer, consent: false })} />
            <span>{label}</span>
          </label>
        ))}
      </fieldset>
      <label className="check">
        <input type="checkbox" checked={value.ai_generated} onChange={(e) => set({ ai_generated: e.target.checked, consent: false })} />
        <span>
          {t('Altered or synthetic content', 'Nội dung đã chỉnh sửa hoặc tạo bằng AI')}
          <small>{t('Turn on if realistic scenes or people were changed or generated.', 'Bật nếu cảnh hoặc người trông như thật đã bị chỉnh sửa hoặc được tạo ra.')}</small>
        </span>
      </label>
      <label className="check consent">
        <input type="checkbox" checked={value.consent} onChange={(e) => set({ consent: e.target.checked })} />
        <span>
          <Certification />
        </span>
      </label>
    </>
  );
}

function Summary({ creator, value }: { creator: Channel; value: YouTubeSettings }) {
  const t = useT();
  const privacyNames = usePrivacyNames();
  return (
    <>
      <b>{creator.name}</b>
      {`: “${value.title}”, ${t('visible to', 'người xem')}: ${privacyNames[value.privacy] ?? '—'}, ${
        value.made_for_kids === 'yes' ? t('made for kids', 'dành cho trẻ em') : t('not made for kids', 'không dành cho trẻ em')
      }`}
      <small>
        <Certification />
      </small>
    </>
  );
}

export const youtube: PlatformUI<Channel, YouTubeSettings> = {
  name: 'YouTube',
  maxCaption: maxDescription,
  empty: emptyYouTube,
  Fields,
  Summary,
  captionIgnored: () => false,
  useBlocker: () => {
    const t = useT();
    const text: Record<YouTubeProblem, string> = {
      title: t('Enter a YouTube title.', 'Nhập tiêu đề YouTube.'),
      title_long: t(`The title is longer than ${maxTitle} characters.`, `Tiêu đề dài quá ${maxTitle} ký tự.`),
      description_long: t(`The description is longer than ${maxDescription} bytes.`, `Mô tả dài quá ${maxDescription} byte.`),
      angle: t('YouTube does not allow < or > in the title or description.', 'YouTube không cho dùng < hoặc > trong tiêu đề và mô tả.'),
      privacy: t('Choose who can see this video.', 'Chọn ai được xem video này.'),
      kids: t('Say whether this video is made for kids.', 'Hãy cho biết video có dành cho trẻ em không.'),
      consent: t('Agree to the statement above to continue.', 'Hãy đồng ý với nội dung phía trên để tiếp tục.'),
    };
    return (settings, _, description) => {
      const code = youtubeProblem(settings, description);
      return code && text[code];
    };
  },
  toSend: (settings) => settings,
  copy: copyYouTube,
  restore: (saved) => ({ ...emptyYouTube, ...(saved as Partial<YouTubeSettings>), consent: false }),
  withoutConsent: (settings) => (settings.consent ? { ...settings, consent: false } : settings),
};
