import { useT } from '../i18n';
import type { Editor, PlatformUI } from './types';

type Page = { name: string };
type FacebookSettings = { title: string; draft: boolean };

const maxCaption = 5000;
const maxTitle = 255;
const empty: FacebookSettings = { title: '', draft: false };

function Fields({ creator, value, onChange }: Editor<Page, FacebookSettings>) {
  const t = useT();
  return (
    <>
      <div className="creator">
        <div>
          {t('Posting to the Page', 'Đăng lên Trang')} <strong>{creator.name}</strong>
          <small>
            {value.draft
              ? t('Saved as an unpublished draft. Only Page admins see it until one of them posts it.', 'Lưu thành bản nháp chưa đăng. Chỉ quản trị viên Trang thấy cho đến khi đăng.')
              : t('Videos posted to a Page are public.', 'Video đăng lên Trang là công khai.')}
          </small>
        </div>
      </div>
      <label className="field">
        {t('Title (optional)', 'Tiêu đề (không bắt buộc)')}
        <input value={value.title} onChange={(e) => onChange({ ...value, title: e.target.value })} />
      </label>
      <label className="check">
        <input type="checkbox" checked={value.draft} onChange={(e) => onChange({ ...value, draft: e.target.checked })} />
        {t('Save as a draft, do not publish', 'Lưu nháp, không đăng')}
      </label>
      <p className="note">{t('The caption above is the text of the post.', 'Nội dung phía trên là phần chữ của bài đăng.')}</p>
    </>
  );
}

function Summary({ creator, value }: { creator: Page; value: FacebookSettings }) {
  const t = useT();
  return (
    <>
      <b>{creator.name}</b>: {value.draft ? t('unpublished draft on the Page', 'bản nháp chưa đăng trên Trang') : t('public video on the Page', 'video công khai trên Trang')}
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
