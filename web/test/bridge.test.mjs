// Conformance test for the browser bridge.
//
// It loads the very same pwdg.wasm that ships to the browser into Node, then
// exercises the JSON API the page uses. This is the only part of the PWA that
// can be verified without a browser, so it checks the semantics that must not
// drift from internal/core: length, guaranteed character classes, passphrase
// shape, PIN shape and entropy reporting.
//
//     node web/test/bridge.test.mjs

import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import vm from 'node:vm';

const here = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(here, '..');

vm.runInThisContext(readFileSync(path.join(webDir, 'vendor/wasm_exec.js'), 'utf8'), {
  filename: 'wasm_exec.js',
});

const go = new Go();
const { instance } = await WebAssembly.instantiate(readFileSync(path.join(webDir, 'pwdg.wasm')), go.importObject);
go.run(instance); // blocks in the Go program; the callbacks stay alive

for (let i = 0; i < 500 && !globalThis.pwdgReady; i += 1) {
  await new Promise((resolve) => setTimeout(resolve, 10));
}
if (!globalThis.pwdgReady) {
  throw new Error('the bridge did not start');
}

function call(method, params = {}) {
  return JSON.parse(globalThis.pwdgCall(JSON.stringify({ method, params })));
}

let failures = 0;
function check(name, fn) {
  try {
    fn();
    console.log(`ok   ${name}`);
  } catch (err) {
    failures += 1;
    console.error(`FAIL ${name}: ${err.message}`);
  }
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

check('generate: length and classes', () => {
  const reply = call('generate', {
    length: 20,
    upper: true,
    lower: true,
    digits: true,
    special: true,
    specialChars: '!@#',
    excludeLookalikes: false,
  });
  assert(reply.ok, reply.error);
  const { password, entropyBits, crackSeconds } = reply.data;
  assert(password.length === 20, `length ${password.length}`);
  assert(/[A-Z]/.test(password), 'no upper-case letter');
  assert(/[a-z]/.test(password), 'no lower-case letter');
  assert(/[0-9]/.test(password), 'no digit');
  assert(/[!@#]/.test(password), 'no special character');
  assert(entropyBits > 0 && crackSeconds > 0, 'entropy not reported');
});

check('generate: look-alikes are filtered', () => {
  const reply = call('generate', {
    length: 64,
    upper: true,
    lower: true,
    digits: true,
    special: false,
    specialChars: '',
    excludeLookalikes: true,
  });
  assert(reply.ok, reply.error);
  assert(!/[Il1|0oO]/.test(reply.data.password), `look-alike in ${reply.data.password}`);
});

check('generate: two calls differ', () => {
  const options = { length: 24, upper: true, lower: true, digits: true, special: false, specialChars: '', excludeLookalikes: true };
  const first = call('generate', options).data.password;
  const second = call('generate', options).data.password;
  assert(first !== second, 'generate returned the same password twice');
});

check('generate: impossible policy is rejected', () => {
  const reply = call('generate', {
    length: 2,
    upper: true,
    lower: true,
    digits: true,
    special: true,
    specialChars: '!',
    excludeLookalikes: true,
  });
  assert(!reply.ok, 'invalid policy was accepted');
  assert(/length/.test(reply.error), `unexpected error: ${reply.error}`);
});

check('passphrase: word count and separator', () => {
  const reply = call('passphrase', { words: 6, separator: '-', capitalize: false, addDigit: false });
  assert(reply.ok, reply.error);
  const parts = reply.data.passphrase.split('-');
  assert(parts.length === 6, `got ${parts.length} words`);
  assert(reply.data.entropyBits > 70, `entropy ${reply.data.entropyBits}`);
});

check('pin: digits only', () => {
  const reply = call('pin', { length: 8 });
  assert(reply.ok, reply.error);
  assert(/^[0-9]{8}$/.test(reply.data.pin), `bad pin ${reply.data.pin}`);
});

check('presets: four known policies', () => {
  const reply = call('presets');
  assert(reply.ok, reply.error);
  const ids = reply.data.map((preset) => preset.id);
  for (const want of ['nist', 'windows-ad', 'pci-dss', 'legacy-compat']) {
    assert(ids.includes(want), `missing preset ${want} (got ${ids.join(', ')})`);
  }
  const nist = reply.data.find((preset) => preset.id === 'nist');
  assert(nist.length >= 16, `nist length ${nist.length}`);
});

check('themes: the ten desktop palettes, in order', () => {
  const reply = call('themes');
  assert(reply.ok, reply.error);
  const names = reply.data.map((palette) => palette.name);
  const want = ['Dark', 'Light', 'Pink', 'Green', 'Red', 'Blue', 'Purple', 'Orange', 'Cyber', 'Terminal'];
  assert(names.length === want.length, `got ${names.length} themes`);
  assert(names.join(',') === want.join(','), `order drifted: ${names.join(', ')}`);

  const dark = reply.data[0];
  assert(dark.background.toLowerCase() === '#2d2d2d', `Dark background ${dark.background}`);
  assert(dark.foreground.toLowerCase() === '#ffffff', `Dark foreground ${dark.foreground}`);
  for (const palette of reply.data) {
    for (const key of ['background', 'foreground', 'buttonBg', 'entryBg', 'success']) {
      assert(/^#[0-9a-f]{6}$/i.test(palette[key]), `${palette.name}.${key} = ${palette[key]}`);
    }
  }
});

check('unknown method is an error, not a crash', () => {
  const reply = call('nope');
  assert(!reply.ok, 'unknown method accepted');
  assert(/unknown method/.test(reply.error), reply.error);
});

if (failures > 0) {
  console.error(`\n${failures} check(s) failed`);
  process.exit(1);
}
console.log('\nall bridge checks passed');
process.exit(0);
