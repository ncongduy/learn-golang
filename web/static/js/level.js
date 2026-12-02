// A puzzle level: one widget per puzzle type, checking, stars and reveal.
import { api, AuthError } from './api.js';
import { el, starText } from './dom.js';
import { highlight, showCode } from './code.js';
import { levelTypeNames } from './map.js';

const GAP = '___';
const REVEAL_AFTER = 3;

// renderLevel returns the screen for level n (1-based) of chapter ch.
export function renderLevel(ch, n, ctx) {
  const lvl = ch.levels[n - 1];
  const widget = widgets[lvl.type](lvl);
  let wrongSoFar = 0;

  const feedback = el('p', { class: 'feedback', role: 'status' });
  const revealBtn = el('button', { class: 'btn secondary', hidden: true, onclick: reveal }, 'Reveal answer');
  const checkBtn = el('button', { class: 'btn', onclick: check }, 'Check');
  const result = el('section', { class: 'card result', hidden: true });

  async function check() {
    const attempt = widget.attempt();
    if (attempt === null) {
      feedback.className = 'feedback hint';
      feedback.textContent = widget.emptyHint;
      return;
    }
    checkBtn.disabled = true;
    try {
      const res = await api('POST', `/api/level/${ch.id}/${n}/check`, { attempt, wrongSoFar });
      if (res.correct) {
        await solved(res.stars, 'Solved!');
        return;
      }
      wrongSoFar++;
      feedback.className = 'feedback bad';
      feedback.textContent = wrongSoFar === 1
        ? 'Not quite. Have another look and try again.'
        : `Not quite (${wrongSoFar} tries). Read the code line by line.`;
      if (wrongSoFar >= REVEAL_AFTER) revealBtn.hidden = false;
    } catch (err) {
      showError(err);
    } finally {
      checkBtn.disabled = result.hidden === false;
    }
  }

  async function reveal() {
    try {
      const res = await api('POST', `/api/level/${ch.id}/${n}/reveal`);
      widget.showAnswer();
      await solved(res.stars, 'Answer revealed');
    } catch (err) {
      showError(err);
    }
  }

  // A lost connection is handled by the app (it shows the reconnect
  // screen); anything else is shown next to the buttons.
  function showError(err) {
    if (err instanceof AuthError) return;
    feedback.className = 'feedback bad';
    feedback.textContent = `Something went wrong: ${err.message}`;
  }

  async function solved(stars, title) {
    widget.lock();
    checkBtn.disabled = true;
    revealBtn.hidden = true;
    feedback.textContent = '';
    const next = n < ch.levels.length ? `#/level/${ch.id}/${n + 1}` : `#/boss/${ch.id}`;
    result.replaceChildren(...[
      el('h2', {}, title, ' ', el('span', { class: 'result-stars', 'aria-label': `${stars} of 3 stars` }, starText(stars))),
      el('p', {}, lvl.explanation),
      lvl.type === 'spot-bug' ? el('div', { class: 'fix' },
        el('p', {}, `The bug was on line ${lvl.bugLine}. The fixed line:`),
        showCode(lvl.fix.trim())) : null,
      el('p', { class: 'learn' }, 'Learn more: ', ch.learnMore.flatMap((l, i) => [
        i ? ' · ' : null, el('a', { href: l.url, target: '_blank', rel: 'noopener' }, l.title)])),
      el('a', { class: 'btn', href: next }, n < ch.levels.length ? `Next: level ${n + 1} →` : `Face the boss: ${ch.boss.emoji} ${ch.boss.name} →`),
    ].filter(Boolean));
    result.hidden = false;
    await ctx.refresh().catch(() => {}); // the header can wait
    result.querySelector('a.btn').focus();
  }

  return [
    el('a', { href: `#/land/${ch.id}`, class: 'back' }, `← ${ch.land}`),
    el('p', { class: 'muted level-kind' }, `Level ${n} of ${ch.levels.length} · ${levelTypeNames[lvl.type]}`),
    el('h1', { class: 'page-title prompt' }, lvl.prompt),
    el('div', { class: 'widget' }, widget.node),
    el('div', { class: 'actions' }, checkBtn, revealBtn, feedback),
    result,
  ];
}

const widgets = {
  predict(lvl) {
    const name = 'choice';
    const radios = lvl.choices.map((c) => el('input', { type: 'radio', name, value: c }));
    return {
      node: [
        showCode(lvl.code),
        el('fieldset', { class: 'choices' },
          el('legend', {}, 'It prints:'),
          lvl.choices.map((c, i) => el('label', { class: 'choice' }, radios[i], el('code', {}, c)))),
      ],
      emptyHint: 'Pick one of the answers first.',
      attempt() {
        const picked = radios.find((r) => r.checked);
        return picked ? { choice: picked.value } : null;
      },
      showAnswer() {
        radios.forEach((r) => { r.checked = r.value === lvl.answer; });
      },
      lock() {
        radios.forEach((r) => { r.disabled = true; });
      },
    };
  },

  order(lvl) {
    let lines = shuffled(lvl.lines);
    let dragFrom = null;
    let locked = false;
    const list = el('ol', { class: 'order-list' });

    function move(from, to) {
      if (locked || to < 0 || to >= lines.length || from === to) return;
      const [line] = lines.splice(from, 1);
      lines.splice(to, 0, line);
      draw();
      // Keep keyboard focus on the moved line, on the other arrow once it
      // reaches the top or bottom.
      const row = list.children[to];
      const same = row.querySelector(from < to ? '.down' : '.up');
      (same.disabled ? row.querySelector(from < to ? '.up' : '.down') : same).focus();
    }

    function draw() {
      list.replaceChildren(...lines.map((line, i) => el('li', {
        class: 'order-line',
        draggable: locked ? 'false' : 'true',
        ondragstart: (e) => { dragFrom = i; e.dataTransfer.effectAllowed = 'move'; },
        ondragover: (e) => e.preventDefault(),
        ondrop: (e) => { e.preventDefault(); if (dragFrom !== null) move(dragFrom, i); dragFrom = null; },
      },
      el('span', { class: 'grip', 'aria-hidden': 'true' }, '⠿'),
      el('code', { class: 'cm-s-gopher' }, highlight(line.replace(/^\t+/, (t) => '    '.repeat(t.length)))),
      el('span', { class: 'move' },
        el('button', { class: 'up', 'aria-label': `Move line ${i + 1} up`, disabled: locked || i === 0, onclick: () => move(i, i - 1) }, '↑'),
        el('button', { class: 'down', 'aria-label': `Move line ${i + 1} down`, disabled: locked || i === lines.length - 1, onclick: () => move(i, i + 1) }, '↓')))));
    }
    draw();
    return {
      node: [lvl.before ? showCode(lvl.before) : null, list, lvl.after ? showCode(lvl.after) : null],
      attempt: () => ({ lines: [...lines] }),
      showAnswer() { lines = [...lvl.lines]; draw(); },
      lock() { locked = true; draw(); },
    };
  },

  'spot-bug'(lvl) {
    let picked = 0;
    const codeLines = lvl.code.replace(/\n$/, '').split('\n');
    const buttons = codeLines.map((line, i) => el('button', {
      class: 'code-line',
      'aria-pressed': 'false',
      onclick: () => select(i + 1),
    }, el('span', { class: 'ln' }, String(i + 1)), el('code', {}, highlight(line || ' '))));
    function select(n) {
      picked = n;
      buttons.forEach((b, i) => b.setAttribute('aria-pressed', String(i + 1 === n)));
    }
    return {
      node: el('div', { class: 'code-block cm-s-gopher lines' }, buttons),
      emptyHint: 'Click the line you think has the bug first.',
      attempt: () => (picked ? { line: picked } : null),
      showAnswer() { select(lvl.bugLine); },
      lock() { buttons.forEach((b) => { b.disabled = true; }); },
    };
  },

  'fill-blank'(lvl) {
    const parts = lvl.code.split(GAP);
    const inputs = parts.slice(1).map((_, i) => {
      const input = el('input', {
        class: 'gap', type: 'text', spellcheck: 'false', autocomplete: 'off',
        'aria-label': `Gap ${i + 1}`,
        oninput: () => grow(input),
      });
      return input;
    });
    function grow(input) {
      input.style.width = `${Math.max(input.value.length, 3) + 1}ch`;
    }
    inputs.forEach(grow);
    const pre = el('pre', { class: 'code-block cm-s-gopher' },
      parts.flatMap((p, i) => [highlight(p), inputs[i] || null]));
    return {
      node: pre,
      emptyHint: 'Fill in every gap first.',
      attempt() {
        const gaps = inputs.map((i) => i.value);
        return gaps.every((g) => g.trim() !== '') ? { gaps } : null;
      },
      showAnswer() { inputs.forEach((input, i) => { input.value = lvl.answers[i][0]; grow(input); }); },
      lock() { inputs.forEach((i) => { i.readOnly = true; }); },
    };
  },
};

// shuffled returns the lines in a random order that is never the correct
// one.
function shuffled(lines) {
  const correct = lines.join('\n');
  let out = [...lines];
  for (let tries = 0; tries < 50 && out.join('\n') === correct; tries++) {
    for (let i = out.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [out[i], out[j]] = [out[j], out[i]];
    }
  }
  return out;
}
