import assert from 'node:assert/strict';
import { test } from 'node:test';
import { copyTo, emptySettings, problem, toSend, type CreatorInfo, type TikTokSettings } from './tiktok.rules.ts';

const creator: CreatorInfo = {
  creator_nickname: 'n',
  creator_username: 'u',
  creator_avatar_url: '',
  privacy_level_options: ['PUBLIC_TO_EVERYONE', 'SELF_ONLY'],
  comment_disabled: false,
  duet_disabled: true,
  stitch_disabled: false,
  max_video_post_duration_sec: 60,
};
const ready: TikTokSettings = { ...emptySettings, mode: 'direct', privacy_level: 'SELF_ONLY', consent: true };

test('nothing is preselected', () => {
  assert.equal(problem(emptySettings, creator, '', 10), 'mode');
  assert.equal(problem({ ...emptySettings, mode: 'direct' }, creator, '', 10), 'privacy');
  assert.ok(Object.values(emptySettings).every((value) => !value));
});

test('posting rules', () => {
  assert.equal(problem(ready, creator, 'hi', 60), null);
  assert.equal(problem(ready, creator, 'hi', 61), 'too_long');
  assert.equal(problem({ ...ready, consent: false }, creator, '', 1), 'consent');
  assert.equal(problem({ ...ready, disclose: true }, creator, '', 1), 'disclosure');
  assert.equal(problem({ ...ready, disclose: true, branded_content: true }, creator, '', 1), 'private_branded');
  assert.equal(problem({ ...ready, privacy_level: 'FOLLOWER_OF_CREATOR' }, creator, '', 1), 'privacy');
  assert.equal(problem(ready, creator, 'a'.repeat(2201), 1), 'caption');
});

test('hidden or disabled choices are not sent', () => {
  const sent = toSend({ ...ready, allow_duet: true, your_brand: true }, creator);
  assert.equal(sent.allow_duet, false);
  assert.equal(sent.your_brand, false);
  assert.equal(toSend({ ...ready, mode: 'inbox' }, creator).privacy_level, '');
});

test('copying leaves audience, interactions and agreement to the user', () => {
  const source = { ...ready, allow_comment: true, allow_stitch: true, disclose: true, your_brand: true };
  const copy = copyTo(toSend(source, creator));
  assert.deepEqual(
    [copy.privacy_level, copy.allow_comment, copy.allow_duet, copy.allow_stitch, copy.consent],
    ['', false, false, false, false]
  );
  assert.deepEqual([copy.mode, copy.disclose, copy.your_brand], ['direct', true, true]);
  assert.equal(problem(copy, creator, '', 1), 'privacy');
});

test('nothing hidden by inbox mode is copied', () => {
  const source: TikTokSettings = { ...ready, mode: 'inbox', disclose: true, branded_content: true };
  const copy = copyTo(toSend(source, creator));
  assert.equal(copy.disclose, false);
  assert.equal(copy.branded_content, false);
});
