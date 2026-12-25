import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const readJSON = (path) => JSON.parse(readFileSync(new URL(`../../${path}`, import.meta.url)));

// semantic-release loads @semantic-release/npm by default when the configuration
// lists no plugins. That plugin needs the real npm, which is a placeholder here.
test('release configuration explicitly excludes the npm plugin', () => {
  const config = readJSON('.releaserc.json');
  assert.ok(Array.isArray(config.plugins) && config.plugins.length > 0);
  const names = config.plugins.map(plugin => Array.isArray(plugin) ? plugin[0] : plugin);
  assert.ok(!names.some(name => name === '@semantic-release/npm' || name === 'npm'));
});

test('the lockfile installs the npm placeholder and no real npm', () => {
  const { packages } = readJSON('package-lock.json');
  const npmPaths = Object.keys(packages).filter(path => /(^|\/)node_modules\/npm(\/|$)/.test(path));
  assert.deepEqual(npmPaths, ['node_modules/npm']);
  assert.equal(packages['node_modules/npm'].link, true);
  assert.equal(packages['node_modules/npm'].resolved, '.github/stubs/npm');
});
