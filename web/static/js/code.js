// Go code display and editing, using the vendored CodeMirror 5 (loaded as
// the global CodeMirror by index.html).
import { el } from './dom.js';

// highlight returns src as syntax-coloured spans.
export function highlight(src) {
  const frag = document.createDocumentFragment();
  CodeMirror.runMode(src, 'go', (text, style) => {
    frag.append(style ? el('span', { class: style.split(' ').map((s) => `cm-${s}`).join(' ') }, text) : text);
  });
  return frag;
}

// showCode returns a read-only, highlighted block of Go code.
export function showCode(src) {
  return el('pre', { class: 'code-block cm-s-gopher' }, highlight(src));
}

// editor puts a Go editor in parent and returns the CodeMirror instance.
// onChange gets the new text after every edit.
export function editor(parent, src, onChange) {
  const cm = CodeMirror(parent, {
    value: src,
    mode: 'go',
    theme: 'gopher',
    lineNumbers: true,
    indentWithTabs: true,
    tabSize: 4,
    indentUnit: 4,
    viewportMargin: Infinity,
  });
  if (onChange) cm.on('change', () => onChange(cm.getValue()));
  // The editor is often built before it is on the page; measure again once
  // it is.
  requestAnimationFrame(() => cm.refresh());
  return cm;
}
