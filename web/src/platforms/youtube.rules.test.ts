import assert from 'node:assert/strict';
import { test } from 'node:test';
import { copyYouTube, emptyYouTube, youtubeProblem, type YouTubeSettings } from './youtube.rules.ts';

const ready: YouTubeSettings = { title: 'T', privacy: 'public', made_for_kids: 'no', ai_generated: false, consent: true };

test('youtube rules', () => {
  assert.equal(youtubeProblem(emptyYouTube, ''), 'title');
  assert.equal(youtubeProblem(ready, 'ok'), null);
  assert.equal(youtubeProblem({ ...ready, title: 'á'.repeat(101) }, ''), 'title_long');
  assert.equal(youtubeProblem(ready, 'á'.repeat(2501)), 'description_long');
  assert.equal(youtubeProblem(ready, '<b>'), 'angle');
  assert.equal(youtubeProblem({ ...ready, privacy: '' }, ''), 'privacy');
  assert.equal(youtubeProblem({ ...ready, made_for_kids: '' }, ''), 'kids');
  assert.equal(youtubeProblem({ ...ready, consent: false }, ''), 'consent');
});

test('copying a youtube channel leaves visibility, audience and agreement', () => {
  const copy = copyYouTube(ready);
  assert.deepEqual([copy.title, copy.privacy, copy.made_for_kids, copy.consent], ['T', '', '', false]);
});
