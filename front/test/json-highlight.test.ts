import { describe, expect, it } from 'vitest';

import { highlightJsonLines } from '@/pages/rules/json-highlight';

function renderLines(lines: string[]): HTMLElement {
  const container = document.createElement('pre');
  container.innerHTML = lines.join('\n');
  return container;
}

describe('JSON config highlighting', () => {
  it('renders HTML payloads in keys and values as text instead of elements', () => {
    const keyPayload = '<img src=x onerror=alert(1)>';
    const valuePayload = '<svg onload=alert(2)>&lt;img&gt;&';
    const raw = JSON.stringify({ [keyPayload]: valuePayload }, null, 4);

    const html = highlightJsonLines(raw).join('\n');
    const rendered = renderLines([html]);

    expect(rendered.querySelector('img, svg')).toBeNull();
    expect(rendered.textContent).toContain(keyPayload);
    expect(rendered.textContent).toContain(valuePayload);
    expect(html).toContain('&lt;img src=x onerror=alert(1)&gt;');
    expect(html).toContain('&lt;svg onload=alert(2)&gt;&amp;lt;img&amp;gt;&amp;');
  });

  it('preserves syntax highlighting for normal JSON values', () => {
    const raw = JSON.stringify({
      name: 'agent',
      enabled: true,
      retries: 3,
      fallback: null,
    }, null, 4);

    const rendered = renderLines(highlightJsonLines(raw));

    expect(rendered.querySelector('.json-key')?.textContent).toBe('"name"');
    expect(rendered.querySelector('.json-string')?.textContent).toBe('"agent"');
    expect(rendered.querySelector('.json-bool')?.textContent).toBe('true');
    expect(rendered.querySelector('.json-num')?.textContent).toBe('3');
    expect(rendered.querySelector('.json-null')?.textContent).toBe('null');
    expect(rendered.querySelector('.json-bracket-y')?.textContent).toBe('{');
  });

  it('returns no lines for empty input', () => {
    expect(highlightJsonLines('')).toEqual([]);
  });
});
