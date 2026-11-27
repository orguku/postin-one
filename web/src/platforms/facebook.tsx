import { useT } from '../i18n';
import type { Editor, PlatformUI } from './types';

type Page = { name: string };
type FacebookSettings = { title: string };

const maxCaption = 5000;
const maxTitle = 255;
const empty: FacebookSettings = { title: '' };

function Fields({ creator, value, onChange }: Editor<Page, FacebookSettings>) {
  const t = useT();
  return (
    <>
      <div className="creator">
        <div>
          {t('Posting to the Page', 'Đăng lên Trang')} <strong>{creator.name}</strong>
          <small>{t('Videos posted to a Page are public.', 'Video đăng lên Trang là công khai.')}</small>
        </div>
      </div>
      <label className="field">
        {t('Title (optional)', 'Tiêu đề (không bắt buộc)')}
        <input value={value.title} onChange={(e) => onChange({ title: e.target.value })} />
      </label>
      <p className="note">{t('The caption above is the text of the post.', 'Nội dung phía trên là phần chữ của bài đăng.')}</p>
    </>
  );
}

function Summary({ creator }: { creator: Page }) {
  const t = useT();
  return (
    <>
      <b>{creator.name}</b>: {t('public video on the Page', 'video công khai trên Trang')}
    </>
  );
}

export const facebook: PlatformUI<Page, FacebookSettings> = {
  name: 'Facebook Page',
  maxCaption,
  empty,
  Fields,
  Summary,
  captionIgnored: () => false,
  useBlocker: () => {
    const t = useT();
    return (settings, _, caption) => {
      if ([...settings.title].length > maxTitle) return t(`The title is longer than ${maxTitle} characters.`, `Tiêu đề dài quá ${maxTitle} ký tự.`);
      if ([...caption].length > maxCaption) return t(`The text is longer than ${maxCaption} characters.`, `Nội dung dài quá ${maxCaption} ký tự.`);
      return null;
    };
  },
  toSend: (settings) => settings,
  copy: (settings) => settings,
  restore: (saved) => ({ ...empty, ...(saved as Partial<FacebookSettings>) }),
  withoutConsent: (settings) => settings,
};
