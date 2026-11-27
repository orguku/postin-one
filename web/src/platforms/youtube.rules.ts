// YouTube's upload form rules. The server enforces the same ones.

export type YouTubeSettings = {
  title: string;
  privacy: '' | 'public' | 'unlisted' | 'private';
  made_for_kids: '' | 'yes' | 'no';
  ai_generated: boolean;
  consent: boolean;
};

// Visibility and the audience declaration are never chosen for the user.
export const emptyYouTube: YouTubeSettings = { title: '', privacy: '', made_for_kids: '', ai_generated: false, consent: false };

export const maxTitle = 100;
export const maxDescription = 5000; // bytes

export type YouTubeProblem = 'title' | 'title_long' | 'description_long' | 'angle' | 'privacy' | 'kids' | 'consent';

export function youtubeProblem(settings: YouTubeSettings, description: string): YouTubeProblem | null {
  if (!settings.title.trim()) return 'title';
  if ([...settings.title].length > maxTitle) return 'title_long';
  if (new TextEncoder().encode(description).length > maxDescription) return 'description_long';
  if (/[<>]/.test(settings.title + description)) return 'angle';
  if (!settings.privacy) return 'privacy';
  if (!settings.made_for_kids) return 'kids';
  return settings.consent ? null : 'consent';
}

export const copyYouTube = (source: YouTubeSettings): YouTubeSettings => ({
  ...source,
  privacy: '',
  made_for_kids: '',
  consent: false,
});
