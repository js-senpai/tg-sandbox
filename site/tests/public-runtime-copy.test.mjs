import { test } from 'node:test';
import assert from 'node:assert/strict';
import { pages, knowledge } from '../content.mjs';
import { render, siteConfig } from '../build.mjs';

test('public pages and developer guide omit the retired runtime name', () => {
  const config = siteConfig({ SITE_URL: 'https://example.com' });
  for (const page of pages) {
    assert.doesNotMatch(render(page, config), /\bGo(?:lang|-based)?\b/, page.path);
  }
  assert.doesNotMatch(knowledge(config.origin), /\bGo(?:lang|-based)?\b/, 'plain-text guide');
});
