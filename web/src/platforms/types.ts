import type { ComponentType } from 'react';

export type Editor<O, S> = { creator: O; value: S; onChange: (value: S) => void };

// What a platform adds to the composer. Shared screens use only this.
export type PlatformUI<O = any, S = any> = {
  name: string;
  maxCaption: number;
  empty: S;
  Fields: ComponentType<Editor<O, S>>;
  captionIgnored: (settings: S) => boolean;
  // returns why the post cannot be saved yet, or null
  useBlocker: () => (settings: S, options: O, caption: string, duration: number) => string | null;
  toSend: (settings: S, options: O) => S;
  restore: (saved: unknown) => S;
  // what another account of this platform may take over; give it toSend's result
  copy: (settings: S) => S;
  // what will be posted, shown by the publish button for every account
  Summary: ComponentType<{ creator: O; value: S }>;
  withoutConsent: (settings: S) => S;
};
