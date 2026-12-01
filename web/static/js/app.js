// The app shell: loads content and state, and routes between screens.
import { api, AuthError } from './api.js';

const view = document.getElementById('view');
const starsEl = document.getElementById('stars');

export const game = { book: null, state: null };

// refresh re-reads the player's progress and updates the header.
export async function refresh() {
  game.state = await api('GET', '/api/state');
  starsEl.textContent = `★ ${game.state.stars} / ${game.state.maxStars}`;
}

export function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === 'class') node.className = v;
    else if (k.startsWith('on')) node.addEventListener(k.slice(2), v);
    else if (v !== false && v != null) node.setAttribute(k, v === true ? '' : v);
  }
  node.append(...children.flat().filter((c) => c != null && c !== false));
  return node;
}

function show(...nodes) {
  view.replaceChildren(...nodes);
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

// Screens register themselves here (Tasks 10–12).
export const screens = {
  map: () => [el('h1', {}, 'Map')],
  land: (id) => [el('h1', {}, `Land ${id}`)],
  level: (id, n) => [el('h1', {}, `Level ${id}/${n}`)],
  boss: (id) => [el('h1', {}, `Boss ${id}`)],
};

export function go(hash) {
  location.hash = hash;
}

async function route() {
  try {
    if (!game.book) game.book = await api('GET', '/api/content');
    await refresh();
    const [name, ...args] = location.hash.replace(/^#\/?/, '').split('/').filter(Boolean);
    const screen = screens[name] || screens.map;
    show(...(await screen(...args)));
  } catch (err) {
    if (err instanceof AuthError) showAuth();
    else showError(err);
  }
}

window.addEventListener('hashchange', route);
route();
