// The posting screen rules of TikTok's content sharing guidelines. The server
// enforces the same rules; these drive what the form shows and allows.

export type CreatorInfo = {
  creator_nickname: string;
  creator_username: string;
  creator_avatar_url: string;
  privacy_level_options: string[];
  comment_disabled: boolean;
  duet_disabled: boolean;
  stitch_disabled: boolean;
  max_video_post_duration_sec: number;
};

export type TikTokSettings = {
  mode: '' | 'direct' | 'inbox';
  privacy_level: string;
  allow_comment: boolean;
  allow_duet: boolean;
  allow_stitch: boolean;
  disclose: boolean;
  your_brand: boolean;
  branded_content: boolean;
  ai_generated: boolean;
  consent: boolean;
};

// Nothing that publishes or widens an audience is chosen for the user.
export const emptySettings: TikTokSettings = {
  mode: '',
  privacy_level: '',
  allow_comment: false,
  allow_duet: false,
  allow_stitch: false,
  disclose: false,
  your_brand: false,
  branded_content: false,
  ai_generated: false,
  consent: false,
};

export type Problem =
  | 'too_long'
  | 'mode'
  | 'privacy'
  | 'caption'
  | 'disclosure'
  | 'private_branded'
  | 'consent';

export const maxCaption = 2200;

export function problem(
  settings: TikTokSettings,
  creator: CreatorInfo,
  caption: string,
  duration: number
): Problem | null {
  if (duration > creator.max_video_post_duration_sec) return 'too_long';
  if (!settings.mode) return 'mode';
  if (settings.mode === 'direct') {
    if (!creator.privacy_level_options.includes(settings.privacy_level)) return 'privacy';
    if (caption.length > maxCaption) return 'caption';
    if (settings.disclose && !settings.your_brand && !settings.branded_content) return 'disclosure';
    if (settings.branded_content && settings.privacy_level === 'SELF_ONLY') return 'private_branded';
  }
  return settings.consent ? null : 'consent';
}

// What is sent to the server: choices the screen hides or disables are cleared.
export function toSend(settings: TikTokSettings, creator: CreatorInfo): TikTokSettings {
  if (settings.mode === 'inbox') {
    return { ...emptySettings, mode: 'inbox', consent: settings.consent };
  }
  return {
    ...settings,
    allow_comment: settings.allow_comment && !creator.comment_disabled,
    allow_duet: settings.allow_duet && !creator.duet_disabled,
    allow_stitch: settings.allow_stitch && !creator.stitch_disabled,
    your_brand: settings.disclose && settings.your_brand,
    branded_content: settings.disclose && settings.branded_content,
  };
}

// Another account takes over, on the user's request, how to send and how to
// label the content. TikTok requires the audience to be picked by hand with no
// default and interactions to be turned on by hand, so those start empty on
// every account, and so does the agreement. Pass what toSend returns, so that
// nothing hidden on the source screen is carried over.
export function copyTo(source: TikTokSettings): TikTokSettings {
  return {
    ...source,
    privacy_level: '',
    allow_comment: false,
    allow_duet: false,
    allow_stitch: false,
    consent: false,
  };
}
