// The app shell: loads content and state, and routes between screens.
import { api, AuthError, NOT_CONNECTED } from './api.js';
import { el } from './dom.js';
import { renderMap, renderLand } from './map.js';
import { renderLevel } from './level.js';
import { renderBoss } from './boss.js';

const view = document.getElementById('view');
const starsEl = document.getElementById('stars');

// ctx is what every screen gets: the content, the player's state, and ways
// to refresh that state or move to another screen.
const ctx = {
  book: null,
  state: null,
  async refresh() {
    ctx.state = await api('GET', '/api/state');
    starsEl.textContent = `★ ${ctx.state.stars} / ${ctx.state.maxStars}`;
  },
  go(hash) {
    location.hash = hash;
  },
  chapter(id) {
    return ctx.book.chapters.find((ch) => ch.id === id);
  },
};

function show(...nodes) {
  view.replaceChildren(...nodes.flat().filter(Boolean));
  window.scrollTo(0, 0);
}

function showAuth() {
  starsEl.textContent = '';
  show(el('section', { class: 'card notice' },
    el('h1', {}, 'Not connected'),
    el('p', {}, "This tab isn't connected to the game. Open the link printed in your terminal: it starts with ",
      el('code', {}, 'http://127.0.0.1'), '.'),
    el('p', { class: 'muted' }, 'Restarted the game? It prints a new link each time.')));
}

function showError(err) {
  show(el('section', { class: 'card notice' },
    el('h1', {}, 'Something went wrong'),
    el('p', {}, err.message)));
}

// Each screen returns the nodes to show, a hash to redirect to (a locked
// place), or null to fall back to the map (an unknown place).
const screens = {
  map: () => renderMap(ctx.book, ctx.state),
  land(id) {
    const ch = ctx.chapter(id);
    return ch && ctx.state.unlocks.lands[id] ? renderLand(ch, ctx.state) : null;
  },
  level(id, n) {
    const ch = ctx.chapter(id);
    if (!ch) return null;
    if (!ctx.state.unlocks.levels[`${id}/${n}`]) return `#/land/${id}`;
    return renderLevel(ch, Number(n), ctx);
  },
  boss(id) {
    const ch = ctx.chapter(id);
    if (!ch) return null;
    if (!ctx.state.unlocks.bosses[id]) return `#/land/${id}`;
    return renderBoss(ch, ctx);
  },
};

async function route() {
  try {
    if (!ctx.book) ctx.book = await api('GET', '/api/content');
    await ctx.refresh();
    const [name, ...args] = location.hash.replace(/^#\/?/, '').split('/').filter(Boolean);
    const nodes = await (screens[name] || screens.map)(...args);
    if (nodes === null || typeof nodes === 'string') {
      ctx.go(nodes || '#/');
      return;
    }
    show(nodes);
  } catch (err) {
    if (err instanceof AuthError) showAuth();
    else showError(err);
  }
}

window.addEventListener(NOT_CONNECTED, showAuth);
window.addEventListener('hashchange', route);
route();
