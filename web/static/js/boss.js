// The boss fight: edit real Go, run the real tests, watch the HP drop.
import { api, AuthError } from './api.js';
import { el } from './dom.js';
import { editor, showCode } from './code.js';

export async function renderBoss(ch, ctx) {
  const boss = ch.boss;
  const fileURL = `/api/boss/${ch.id}/file`;
  const file = await api('GET', fileURL);
  let saved = file.content; // what is on disk, as far as we know
  let hintsShown = 0;

  const editorBox = el('div', { class: 'editor' });
  const cm = editor(editorBox, file.content, scheduleSave);
  const dirty = () => cm.getValue() !== saved;

  const status = el('section', { class: 'card boss-status', 'aria-live': 'polite' },
    el('p', { class: 'muted' }, 'Press Run tests to attack. Every test that passes is a hit.'));
  const hints = el('div', { class: 'hints' });
  const testsPanel = el('section', { class: 'card tests-panel', hidden: true },
    el('h2', {}, `The locked tests: ${boss.testFile}`),
    el('p', { class: 'muted' }, "You can read them, but not change them: they're restored before every run."),
    showCode(boss.test));

  const runBtn = el('button', { class: 'btn', onclick: run }, '▶ Run tests');
  const hintBtn = el('button', { class: 'btn secondary', onclick: hint });
  const testsBtn = el('button', { class: 'btn secondary', 'aria-expanded': 'false', onclick: toggleTests }, 'View tests');
  const resetBtn = el('button', { class: 'btn secondary', onclick: reset }, 'Reset');
  labelHint();

  async function save() {
    const content = cm.getValue();
    await api('PUT', fileURL, { content });
    saved = content;
  }

  // The player's code is saved shortly after they stop typing, and at once
  // when they leave the screen or the page, so it is never lost.
  let saveTimer = null;
  function scheduleSave() {
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => {
      if (dirty()) save().catch(() => {});
    }, 800);
  }
  function saveNow() {
    clearTimeout(saveTimer);
    if (!dirty()) return;
    const content = cm.getValue();
    saved = content;
    api('PUT', fileURL, { content }, { keepalive: true }).catch(() => {});
  }
  function onLeave() {
    saveNow();
    if (!document.body.contains(editorBox)) {
      window.removeEventListener('hashchange', onLeave);
      window.removeEventListener('pagehide', onLeave);
    }
  }
  window.addEventListener('hashchange', onLeave);
  window.addEventListener('pagehide', onLeave);

  async function run() {
    runBtn.disabled = true;
    runBtn.textContent = '⏳ Running go test…';
    try {
      // Only save edits made here: an unchanged buffer must never overwrite
      // a newer file from the player's own editor.
      clearTimeout(saveTimer);
      if (dirty()) await save();
      showResult(await api('POST', `/api/boss/${ch.id}/run`));
    } catch (err) {
      if (err instanceof AuthError) return; // the app shows the reconnect screen
      status.replaceChildren(el('p', { class: 'bad' }, err.status === 409 ? 'Already running…' : err.message));
    } finally {
      runBtn.disabled = false;
      runBtn.textContent = '▶ Run tests';
    }
  }

  function output(text, open) {
    return text ? el('details', { class: 'output', open },
      el('summary', {}, 'go test output'),
      el('pre', {}, text)) : null;
  }

  function showResult(res) {
    const views = {
      shielded: () => [
        el('h2', {}, '🛡 Shielded: fix the compile errors first'),
        el('p', {}, "The boss can't be hurt until your code compiles. Read the first error: it gives the file, the line and what's wrong."),
        output(res.output, true),
      ],
      fighting: () => {
        const tests = res.tests || [];
        const failing = tests.filter((t) => !t.passed).length;
        const total = tests.length;
        if (failing === 0) {
          // It compiled, but the test run died before the tests could all
          // report: a panic while starting up, log.Fatal, os.Exit…
          return [
            el('h2', {}, '💥 The test run crashed before the tests could finish'),
            el('p', {}, 'Your code compiled, but something stopped the tests early. Look in the output for "panic" or an exit, and the line it points to.'),
            output(res.output, true),
          ];
        }
        return [
          el('h2', {}, `${boss.emoji} ${boss.name} is still standing`),
          el('div', { class: 'hp', role: 'meter', 'aria-valuemin': '0', 'aria-valuemax': String(total), 'aria-valuenow': String(failing), 'aria-label': 'Boss HP' },
            el('div', { class: 'hp-fill', style: `width: ${total ? (100 * failing) / total : 100}%` })),
          el('p', { class: 'hp-label' }, `${failing}/${total} tests failing`),
          el('ul', { class: 'test-list' }, tests.map((t) => el('li', { class: t.passed ? 'pass' : 'fail' },
            t.passed ? '✓ ' : '✗ ', el('code', {}, t.name)))),
          output(res.output, false),
        ];
      },
      defeated: () => {
        const i = ctx.book.chapters.indexOf(ch);
        const next = ctx.book.chapters[i + 1];
        return [
          el('h2', {}, `🎉 You defeated ${boss.name}!`),
          el('p', {}, 'Every test passes. That is the red → green loop, done for real.'),
          next
            ? el('a', { class: 'btn', href: `#/land/${next.id}` }, `Next land: ${next.land} →`)
            : el('p', { class: 'win' }, "🏆 You've finished every land!"),
        ];
      },
      timeout: () => [
        el('h2', {}, '⏱ Your code ran too long: is there an infinite loop?'),
        el('p', {}, 'The tests were stopped after 20 seconds. Check every loop has a way to end.'),
        output(res.output, false),
      ],
    };
    status.className = `card boss-status ${res.state}`;
    status.replaceChildren(...(views[res.state] || views.fighting)().filter(Boolean));
    if (res.state === 'defeated') ctx.refresh().catch(() => {});
  }

  function labelHint() {
    const total = boss.hints.length;
    hintBtn.textContent = hintsShown < total ? `💡 Hint ${hintsShown + 1}/${total}` : '🔑 Show solution';
    hintBtn.disabled = hintsShown > total;
  }

  function hint() {
    if (hintsShown < boss.hints.length) {
      hints.append(el('p', { class: 'hint' }, `💡 ${boss.hints[hintsShown]}`));
    } else {
      hints.append(el('section', { class: 'card solution' },
        el('h2', {}, '🔑 One way to beat it'),
        el('p', { class: 'muted' }, "Type it into your file yourself (and make sure you understand each line), then run the tests."),
        showCode(boss.solution)));
    }
    hintsShown++;
    labelHint();
  }

  function toggleTests() {
    testsPanel.hidden = !testsPanel.hidden;
    testsBtn.setAttribute('aria-expanded', String(!testsPanel.hidden));
    testsBtn.textContent = testsPanel.hidden ? 'View tests' : 'Hide tests';
  }

  async function reset() {
    if (!confirm('Replace your code with the starter? Your changes will be lost.')) return;
    const res = await api('POST', `/api/boss/${ch.id}/reset`);
    saved = res.content;
    cm.setValue(res.content);
  }

  // Edits made in another editor show up when the player comes back, unless
  // they have unsaved changes here.
  async function onFocus() {
    if (!document.body.contains(editorBox)) {
      window.removeEventListener('focus', onFocus);
      return;
    }
    if (dirty()) return;
    try {
      const latest = await api('GET', fileURL);
      if (latest.content !== saved && !dirty()) {
        saved = latest.content;
        cm.setValue(latest.content);
      }
    } catch {
      // a lost connection shows the reconnect screen; nothing else to do
    }
  }
  window.addEventListener('focus', onFocus);

  return [
    el('a', { href: `#/land/${ch.id}`, class: 'back' }, `← ${ch.land}`),
    el('header', { class: 'boss-head' },
      el('span', { class: 'boss-emoji', 'aria-hidden': 'true' }, boss.emoji),
      el('div', {},
        el('h1', { class: 'page-title' }, boss.name),
        el('p', { class: 'intro' }, boss.intro))),
    el('p', { class: 'file-path' }, 'Your file: ', el('code', {}, file.path), el('span', { class: 'muted' }, ' (or open it in your own editor)')),
    editorBox,
    el('div', { class: 'actions' }, runBtn, hintBtn, testsBtn, resetBtn),
    hints,
    status,
    testsPanel,
  ];
}
