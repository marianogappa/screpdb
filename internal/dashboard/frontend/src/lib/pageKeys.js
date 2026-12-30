const FIELDS = new Set(['input', 'textarea', 'select']);

// keysTaken says a key press belongs to something else than the page: a field being typed in, or a window over it.
export function keysTaken(target, doc = document) {
  return Boolean(target?.isContentEditable) || FIELDS.has(String(target?.tagName || '').toLowerCase()) || Boolean(doc.querySelector('.modal-overlay'));
}
