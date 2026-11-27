import { facebook } from './facebook';
import { tiktok } from './tiktok';
import type { PlatformUI } from './types';
import { youtube } from './youtube';

export const platforms: Record<string, PlatformUI> = { tiktok, facebook, youtube };
