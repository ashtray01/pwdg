'use strict';

// pwdg PWA front end. All generation happens in pwdg.wasm, which is the real
// internal/core compiled for the browser — this file only moves values around
// and never touches randomness.

const el = (id) => document.getElementById(id);

const ui = {
  tabs: ['password', 'passphrase', 'pin'].map((name) => el('tab-' + name)),
  panels: ['password', 'passphrase', 'pin'].map((name) => el('panel-' + name)),
  preset: el('preset'),
  length: el('length'),
  lengthOut: el('length-out'),
  upper: el('upper'),
  lower: el('lower'),
  digits: el('digits'),
  special: el('special'),
  specialChars: el('special-chars'),
  lookalikes: el('lookalikes'),
  generate: el('generate'),
  words: el('words'),
  wordsOut: el('words-out'),
  separator: el('separator'),
  capitalize: el('capitalize'),
  addDigit: el('add-digit'),
  generatePassphrase: el('generate-passphrase'),
  pinLength: el('pin-length'),
  pinOut: el('pin-out'),
  generatePin: el('generate-pin'),
  value: el('value'),
  entropy: el('entropy'),
  status: el('status'),
  copy: el('copy'),
  clear: el('clear'),
  version: el('version'),
  theme: el('theme'),
};

let activeTab = 'password';
let lastValue = '';
let statusTimer = 0;

/** bridge sends one request to the WASM core and parses its JSON reply. */
function bridge(method, params) {
  if (typeof globalThis.pwdgCall !== 'function') {
    throw new Error('the generator is still loading');
  }
  const reply = JSON.parse(globalThis.pwdgCall(JSON.stringify({ method, params })));
  if (!reply.ok) {
    throw new Error(reply.error || 'generation failed');
  }
  return reply.data;
}

function setStatus(text, isError) {
  ui.status.textContent = text;
  ui.status.style.color = isError ? '#c0392b' : '';
  clearTimeout(statusTimer);
  if (text) {
    statusTimer = setTimeout(() => {
      ui.status.textContent = '';
    }, 2600);
  }
}

function formatCrackTime(seconds) {
  const units = [
    ['seconds', 1],
    ['minutes', 60],
    ['hours', 3600],
    ['days', 86400],
    ['years', 31557600],
  ];
  let best = units[0];
  for (const unit of units) {
    if (seconds >= unit[1]) best = unit;
  }
  const value = seconds / best[1];
  const rendered = value >= 1e9 ? '> 1e9' : value >= 100 ? Math.round(value).toLocaleString() : value.toFixed(1);
  return `${rendered} ${best[0]}`;
}

// ---------------------------------------------------------------- themes ---
//
// The ten palettes come from internal/theme via the bridge, so the browser and
// the desktop app can never drift apart. JS turns them into CSS custom
// properties; --border and --muted are blends the palette does not spell out.

const THEME_KEY = 'pwdg.theme';
let themes = [];

function parseHex(hex) {
  const value = parseInt(hex.slice(1), 16);
  return [(value >> 16) & 255, (value >> 8) & 255, value & 255];
}

/** mix(a, b, t) returns a when t is 0 and b when t is 1. */
function mix(a, b, t) {
  const first = parseHex(a);
  const second = parseHex(b);
  const channel = (i) => Math.round(first[i] * (1 - t) + second[i] * t);
  return `#${[0, 1, 2].map((i) => channel(i).toString(16).padStart(2, '0')).join('')}`;
}

function isDark(hex) {
  const [r, g, b] = parseHex(hex);
  return (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255 < 0.5;
}

function applyTheme(palette) {
  const root = document.documentElement.style;
  root.setProperty('--bg', palette.background);
  root.setProperty('--fg', palette.foreground);
  root.setProperty('--btn-bg', palette.buttonBg);
  root.setProperty('--btn-fg', palette.buttonFg);
  root.setProperty('--entry-bg', palette.entryBg);
  root.setProperty('--entry-fg', palette.entryFg);
  root.setProperty('--slider-bg', palette.sliderBg);
  root.setProperty('--slider-trough', palette.sliderTrough);
  root.setProperty('--success', palette.success);
  root.setProperty('--border', mix(palette.foreground, palette.background, 0.78));
  root.setProperty('--muted', mix(palette.foreground, palette.background, 0.45));
  // Keeps native form controls (range track, select popup) in the right scheme.
  document.documentElement.style.colorScheme = isDark(palette.background) ? 'dark' : 'light';
}

function storedTheme() {
  try {
    return localStorage.getItem(THEME_KEY) || 'Dark';
  } catch {
    return 'Dark'; // private mode: fall back to the desktop default
  }
}

function rememberTheme(name) {
  try {
    localStorage.setItem(THEME_KEY, name);
  } catch {
    /* storage is a convenience, never a requirement */
  }
}

function loadThemes() {
  themes = bridge('themes', {});
  for (const palette of themes) {
    const option = document.createElement('option');
    option.value = palette.name;
    option.textContent = palette.name;
    ui.theme.appendChild(option);
  }
  pickTheme(storedTheme());
}

function pickTheme(name) {
  const palette = themes.find((candidate) => candidate.name === name) || themes[0];
  if (!palette) return;
  applyTheme(palette);
  ui.theme.value = palette.name;
  rememberTheme(palette.name);
}

function showResult(secret, entropyBits, crackSeconds) {  lastValue = secret;
  ui.value.textContent = secret;
  ui.entropy.textContent = `${entropyBits.toFixed(1)} bits · about ${formatCrackTime(crackSeconds)} to brute-force`;
}

function selectTab(name) {
  activeTab = name;
  ui.tabs.forEach((tab, i) => {
    const on = ['password', 'passphrase', 'pin'][i] === name;
    tab.setAttribute('aria-selected', String(on));
    ui.panels[i].hidden = !on;
    ui.panels[i].style.display = on ? '' : 'none';
  });
}

function readPasswordParams() {
  return {
    length: Number(ui.length.value),
    upper: ui.upper.checked,
    lower: ui.lower.checked,
    digits: ui.digits.checked,
    special: ui.special.checked,
    specialChars: ui.specialChars.value,
    excludeLookalikes: ui.lookalikes.checked,
  };
}

function applyPreset(preset) {
  ui.length.value = String(preset.length);
  ui.lengthOut.value = String(preset.length);
  ui.upper.checked = preset.upper;
  ui.lower.checked = preset.lower;
  ui.digits.checked = preset.digits;
  ui.special.checked = preset.special;
  ui.lookalikes.checked = preset.excludeLookalikes;
}

async function generatePassword() {
  try {
    const data = bridge('generate', readPasswordParams());
    showResult(data.password, data.entropyBits, data.crackSeconds);
    setStatus('');
  } catch (err) {
    setStatus(err.message, true);
  }
}

function generatePassphrase() {
  try {
    const data = bridge('passphrase', {
      words: Number(ui.words.value),
      separator: ui.separator.value,
      capitalize: ui.capitalize.checked,
      addDigit: ui.addDigit.checked,
    });
    showResult(data.passphrase, data.entropyBits, data.crackSeconds);
    setStatus('');
  } catch (err) {
    setStatus(err.message, true);
  }
}

function generatePin() {
  try {
    const data = bridge('pin', { length: Number(ui.pinLength.value) });
    lastValue = data.pin;
    ui.value.textContent = data.pin;
    ui.entropy.textContent = `${(Number(ui.pinLength.value) * Math.log2(10)).toFixed(1)} bits`;
    setStatus('');
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function copyValue() {
  if (!lastValue) {
    setStatus('Nothing to copy yet', true);
    return;
  }
  try {
    await navigator.clipboard.writeText(lastValue);
    setStatus('Copied to the clipboard');
  } catch {
    // Browsers refuse the async API on insecure origins; fall back to a
    // throwaway textarea, which still requires a user gesture (this click).
    const area = document.createElement('textarea');
    area.value = lastValue;
    area.setAttribute('readonly', '');
    area.style.position = 'fixed';
    area.style.opacity = '0';
    document.body.appendChild(area);
    area.select();
    const ok = document.execCommand('copy');
    area.remove();
    setStatus(ok ? 'Copied to the clipboard' : 'Copy failed', !ok);
  }
}

function clearValue() {
  lastValue = '';
  ui.value.textContent = '—';
  ui.entropy.textContent = '';
  setStatus('');
}

function loadPresets() {
  try {
    const presets = bridge('presets', {});
    for (const preset of presets) {
      const option = document.createElement('option');
      option.value = preset.id;
      option.textContent = preset.name;
      option.title = preset.description;
      ui.preset.appendChild(option);
    }
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function boot() {
  const go = new Go();
  let instance;
  try {
    const source = await WebAssembly.instantiateStreaming(fetch('pwdg.wasm'), go.importObject);
    instance = source.instance;
  } catch {
    const buffer = await (await fetch('pwdg.wasm')).arrayBuffer();
    const source = await WebAssembly.instantiate(buffer, go.importObject);
    instance = source.instance;
  }
  go.run(instance); // never settles: the Go program blocks on select{}

  // main() sets pwdgReady before blocking, but go.run started asynchronously.
  for (let i = 0; i < 200 && !globalThis.pwdgReady; i += 1) {
    await new Promise((resolve) => setTimeout(resolve, 10));
  }
  if (!globalThis.pwdgReady) {
    throw new Error('generator failed to start');
  }

  loadPresets();
  loadThemes();
  ui.generate.disabled = false;
  ui.generatePassphrase.disabled = false;
  ui.generatePin.disabled = false;
  generatePassword();
}

/**
 * showBuildId reveals the commit the site was built from. The CI job replaces
 * the __PWDG_BUILD__ placeholder with the short SHA; a local build keeps the
 * placeholder and the label stays hidden.
 */
function showBuildId() {
  const node = document.getElementById('build');
  if (!node) return;
  const raw = node.textContent.trim();
  const match = raw.match(/build\s+([0-9a-f]{7,40})/i);
  if (!match) {
    node.hidden = true;
    return;
  }
  node.textContent = ` · build ${match[1]}`;
  node.hidden = false;
}

function wire() {
  showBuildId();
  ui.tabs.forEach((tab, i) => tab.addEventListener('click', () => selectTab(['password', 'passphrase', 'pin'][i])));
  ui.length.addEventListener('input', () => {
    ui.lengthOut.value = ui.length.value;
    ui.preset.value = 'custom';
  });
  ui.words.addEventListener('input', () => {
    ui.wordsOut.value = ui.words.value;
  });
  ui.pinLength.addEventListener('input', () => {
    ui.pinOut.value = ui.pinLength.value;
  });
  ui.preset.addEventListener('change', () => {
    if (ui.preset.value === 'custom') return;
    try {
      const presets = bridge('presets', {});
      const chosen = presets.find((p) => p.id === ui.preset.value);
      if (chosen) applyPreset(chosen);
      generatePassword();
    } catch (err) {
      setStatus(err.message, true);
    }
  });
  ui.generate.addEventListener('click', generatePassword);
  ui.generatePassphrase.addEventListener('click', generatePassphrase);
  ui.generatePin.addEventListener('click', generatePin);
  ui.copy.addEventListener('click', copyValue);
  ui.clear.addEventListener('click', clearValue);
  ui.theme.addEventListener('change', () => pickTheme(ui.theme.value));
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && !event.isComposing) {
      event.preventDefault();
      if (activeTab === 'password') generatePassword();
      else if (activeTab === 'passphrase') generatePassphrase();
      else generatePin();
    }
  });

  for (const button of [ui.generate, ui.generatePassphrase, ui.generatePin]) {
    button.disabled = true;
  }
}

if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('sw.js').catch(() => {
      /* offline caching is a bonus; the app still works online */
    });
  });
}

wire();
boot().catch((err) => setStatus(err.message, true));
