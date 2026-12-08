const escapeHtml = (text: string) => text
  .replace(/&/g, '&amp;')
  .replace(/</g, '&lt;')
  .replace(/>/g, '&gt;');

/** Highlights JSON lines as HTML while rendering source content as text. */
export function highlightJsonLines(raw: string): string[] {
  if (!raw) return [];

  const bracketColors = ['json-bracket-y', 'json-bracket-p'];
  let depth = 0;
  const highlight = (text: string) => escapeHtml(text)
    .replace(/"([^"]+)"(\s*:)/g, '<span class="json-key">"$1"</span>$2')
    .replace(/:\s*"([^"]*)"/g, ':  <span class="json-string">"$1"</span>')
    .replace(/:\s*(true|false)/g, ':  <span class="json-bool">$1</span>')
    .replace(/:\s*(-?\d+\.?\d*)/g, ':  <span class="json-num">$1</span>')
    .replace(/:(\s*)([{[])/g, ':  $2')
    .replace(/\b(null)\b/g, '<span class="json-null">$1</span>')
    .replace(/[{}[\]]/g, (match) => {
      let cls;
      if (match === '{' || match === '[') {
        cls = bracketColors[depth % 2];
        depth += 1;
      } else {
        depth -= 1;
        cls = bracketColors[depth % 2];
      }
      return `<span class="${cls}">${match}</span>`;
    });

  return raw.split('\n').map(line => highlight(line));
}
