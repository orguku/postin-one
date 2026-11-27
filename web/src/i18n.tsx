import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';

export type Language = 'en' | 'vi';

const Context = createContext<{ language: Language; set: (l: Language) => void }>({
  language: 'en',
  set: () => {},
});

const initial = (): Language => {
  const saved = localStorage.getItem('language');
  if (saved === 'en' || saved === 'vi') return saved;
  return navigator.language.startsWith('vi') ? 'vi' : 'en';
};

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [language, set] = useState<Language>(initial);
  useEffect(() => {
    localStorage.setItem('language', language);
    document.documentElement.lang = language;
  }, [language]);
  return <Context.Provider value={{ language, set }}>{children}</Context.Provider>;
}

export const useLanguage = () => useContext(Context);

// Both texts sit at the call site: t('Save', 'Lưu').
export function useT() {
  const { language } = useLanguage();
  return (en: string, vi: string) => (language === 'vi' ? vi : en);
}

export function LanguageSwitch() {
  const { language, set } = useLanguage();
  return (
    <select aria-label="Language / Ngôn ngữ" className="language" value={language} onChange={(e) => set(e.target.value as Language)}>
      <option value="en">English</option>
      <option value="vi">Tiếng Việt</option>
    </select>
  );
}
