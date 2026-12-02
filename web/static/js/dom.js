// Tiny DOM helpers shared by every screen.

// el builds an element: el('a', { href: '#/', class: 'x', onclick: fn }, 'text', child).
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

// starText shows best stars out of 3, e.g. ★★☆.
export function starText(n) {
  return '★'.repeat(n) + '☆'.repeat(3 - n);
}
