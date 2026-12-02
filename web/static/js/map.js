// The world map and the land screens.
import { el, starText } from './dom.js';

export const levelTypeNames = {
  predict: 'Predict the output',
  order: 'Put the lines in order',
  'spot-bug': 'Spot the bug',
  'fill-blank': 'Fill the gaps',
};

const levelKey = (id, n) => `${id}/${n}`;

function landStars(ch, state) {
  return ch.levels.reduce((sum, _, i) => sum + (state.progress.levels[levelKey(ch.id, i + 1)] || 0), 0);
}

// renderMap draws every land on one path. The gopher stands on the first
// open land whose boss is not yet defeated.
export function renderMap(book, state) {
  const { unlocks, progress } = state;
  const here = book.chapters.find((ch) => unlocks.lands[ch.id] && !progress.bosses[ch.id]);
  const lands = book.chapters.map((ch, i) => {
    const open = unlocks.lands[ch.id];
    const defeated = progress.bosses[ch.id];
    const dots = ch.levels.map((_, n) => {
      const stars = progress.levels[levelKey(ch.id, n + 1)] || 0;
      return el('span', { class: stars ? 'dot filled' : 'dot', title: `Level ${n + 1}: ${stars}★` });
    });
    const body = [
      el('span', { class: 'land-num' }, here === ch ? '🐹' : String(i + 1)),
      el('span', { class: 'land-text' },
        el('span', { class: 'land-name' }, ch.land),
        el('span', { class: 'land-title' }, `${i + 1} · ${ch.title}`)),
      open
        ? el('span', { class: 'land-progress' },
          el('span', { class: 'dots' }, dots),
          el('span', { class: 'land-stars' }, `${landStars(ch, state)}/${3 * ch.levels.length}★`),
          el('span', { class: defeated ? 'boss-mark beaten' : 'boss-mark', title: defeated ? 'Boss defeated' : 'Boss' },
            defeated ? '✓' : '☠'))
        : el('span', { class: 'lock', 'aria-label': 'Locked' }, '🔒'),
    ];
    return el('li', { class: `land ${open ? 'open' : 'locked'}${defeated ? ' done' : ''}` },
      open ? el('a', { class: 'land-card', href: `#/land/${ch.id}` }, body) : el('div', { class: 'land-card' }, body));
  });
  return [
    el('h1', { class: 'page-title' }, 'World map'),
    el('p', { class: 'muted' }, 'Clear every level in a land, then beat its boss with real Go code to open the next land.'),
    el('ol', { class: 'path' }, lands),
  ];
}

// renderLand shows one land: its story, its levels and its boss.
export function renderLand(ch, state) {
  const { unlocks, progress } = state;
  const levels = ch.levels.map((lvl, i) => {
    const n = i + 1;
    const key = levelKey(ch.id, n);
    const stars = progress.levels[key] || 0;
    const label = [
      el('span', { class: 'step-name' }, `Level ${n}`),
      el('span', { class: 'step-kind' }, levelTypeNames[lvl.type] || lvl.type),
      el('span', { class: 'step-stars' }, unlocks.levels[key] ? starText(stars) : '🔒'),
    ];
    return el('li', {}, unlocks.levels[key]
      ? el('a', { class: 'step', href: `#/level/${ch.id}/${n}` }, label)
      : el('span', { class: 'step locked', role: 'link', 'aria-disabled': 'true' }, label));
  });
  const boss = ch.boss;
  const bossLabel = [
    el('span', { class: 'step-name' }, `${boss.emoji} ${boss.name}`),
    el('span', { class: 'step-kind' }, 'Boss: write real Go'),
    el('span', { class: 'step-stars' }, progress.bosses[ch.id] ? '✓ defeated' : unlocks.bosses[ch.id] ? '☠' : '🔒'),
  ];
  levels.push(el('li', {}, unlocks.bosses[ch.id]
    ? el('a', { class: 'step boss', href: `#/boss/${ch.id}` }, bossLabel)
    : el('span', { class: 'step boss locked', role: 'link', 'aria-disabled': 'true' }, bossLabel)));
  return [
    el('a', { href: '#/', class: 'back' }, '← World map'),
    el('h1', { class: 'page-title' }, ch.land),
    el('p', { class: 'muted' }, ch.title),
    el('p', { class: 'intro' }, ch.intro),
    el('ol', { class: 'steps' }, levels),
    el('section', { class: 'learn-more' },
      el('h2', {}, 'Learn more'),
      el('ul', {}, ch.learnMore.map((l) => el('li', {}, el('a', { href: l.url, target: '_blank', rel: 'noopener' }, l.title))))),
  ];
}
