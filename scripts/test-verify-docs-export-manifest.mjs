import assert from 'node:assert/strict';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { execFileSync, spawnSync } from 'node:child_process';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const verifier = fileURLToPath(new URL('./verify-docs-export-manifest.mjs', import.meta.url));

function check({ privateOnly = false, companion = null, extra = null } = {}) {
  const root = mkdtempSync(path.join(tmpdir(), 'docs-export-gate-'));
  try {
    const files = {
      'conformance/examples_manifest.json': JSON.stringify({ examples: privateOnly ? [] : [{ category: 'integrations', name: 'demo' }] }),
      'conformance/docs_export_manifest.json': JSON.stringify({ schema_version: 1, companion_docs: companion ? [{ source: companion, title: 'Title', description: 'Description' }] : [] }),
      'docs/internal/audit.md': '# Private evidence\n',
    };
    if (!privateOnly) files['examples/integrations/demo/README.md'] = '# Demo\n';
    if (extra) files[extra] = '# Additional note\n';
    for (const [name, text] of Object.entries(files)) {
      mkdirSync(path.dirname(path.join(root, name)), { recursive: true });
      writeFileSync(path.join(root, name), text);
    }
    execFileSync('git', ['init', '-q'], { cwd: root });
    execFileSync('git', ['add', '.'], { cwd: root });
    return spawnSync(process.execPath, [verifier], { cwd: root, encoding: 'utf8' });
  } finally { rmSync(root, { recursive: true, force: true }); }
}

test('private tracked evidence does not invalidate canonical public pages', () => {
  const result = check();
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /1 canonical example README/);
});

test('private-only repository exports zero public pages', () => {
  const result = check({ privateOnly: true });
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /0 canonical example README/);
  assert.match(result.stdout, /0 approved companion/);
});

test('private manifest entries remain strictly rejected', () => {
  const result = check({ companion: 'docs/internal/audit.md' });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /not eligible for docs export/);
});

test('unapproved immediate public companion still blocks export', () => {
  const result = check({ extra: 'examples/integrations/demo/extra.md' });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /Unapproved immediate companion/);
});

test('private payload inside example inventory still blocks export', () => {
  const result = check({ extra: 'examples/integrations/demo/internal/payload.md' });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /not eligible for docs export/);
});
