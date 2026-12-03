import test from 'node:test';
import assert from 'node:assert/strict';
import { HOMEPAGE_URL, listPresets, getPreset, buildWorkflowUrl } from '../dist/index.mjs';

test('presets and urls', () => {
  assert.ok(listPresets().length >= 5);
  assert.equal(getPreset('caption-top-strip')?.id, 'caption-top-strip');
  assert.equal(buildWorkflowUrl(), HOMEPAGE_URL);
});
