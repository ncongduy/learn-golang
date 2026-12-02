// Calls to the game's local API.

// AuthError means this tab has no valid token: the game was restarted, or
// the page was opened without the link printed in the terminal.
export class AuthError extends Error {}

// NOT_CONNECTED is dispatched on window whenever a call gets a 401, so the
// app can show the "open the link in your terminal" screen from anywhere.
export const NOT_CONNECTED = 'gopher:not-connected';

// api calls the game's API. keepalive lets a save finish while the page is
// being left.
export async function api(method, path, body, { keepalive = false } = {}) {
  const opts = { method, headers: {}, keepalive };
  if (body !== undefined) {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(path, opts);
  if (res.status === 401) {
    window.dispatchEvent(new Event(NOT_CONNECTED));
    throw new AuthError('not connected');
  }
  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`;
    try {
      message = (await res.json()).error || message;
    } catch {
      // not JSON: keep the status text
    }
    const err = new Error(message);
    err.status = res.status;
    throw err;
  }
  return res.status === 204 ? null : res.json();
}
