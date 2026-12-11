// The text editor of a text block: format toolbar, HTML view and saving.

import { $, $$, h, toast, askText } from './ui.js';
import { save, track } from './draft.js';

const STYLES = [['p', 'Normal'], ['h2', 'Überschrift groß'], ['h3', 'Überschrift mittel'], ['h4', 'Überschrift klein']];
const NESTED = ':scope > p, :scope > div, :scope > h2, :scope > h3, :scope > h4, :scope > ul, :scope > ol';
const BLOCK_TAGS = ['P', 'DIV', 'H2', 'H3', 'H4', 'UL', 'OL'];

// tidy repairs what execCommand leaves behind: a list inside a paragraph, text outside any paragraph.
// The HTML parser would split these on the next load and leave empty paragraphs.
function tidy(root) {
  for (const el of $$('p, div, h2, h3, h4', root)) {
    if (el.querySelector(NESTED)) el.replaceWith(...el.childNodes);
  }
  let run = null;
  for (const node of [...root.childNodes]) {
    if (node.nodeType === 1 && BLOCK_TAGS.includes(node.tagName)) { run = null; continue; }
    if (!run) {
      if (node.nodeType !== 1 && !node.textContent.trim()) continue;
      run = document.createElement('p');
      node.before(run);
    }
    run.append(node);
  }
}

function cleanHTML(el) {
  const copy = el.cloneNode(true);
  const rename = (node, tag) => {
    const n = document.createElement(tag);
    while (node.firstChild) n.append(node.firstChild);
    node.replaceWith(n);
  };
  copy.querySelectorAll('span').forEach((n) => n.replaceWith(...n.childNodes));
  copy.querySelectorAll('b').forEach((n) => rename(n, 'strong'));
  copy.querySelectorAll('i').forEach((n) => rename(n, 'em'));
  copy.querySelectorAll('div').forEach((n) => rename(n, 'p'));
  tidy(copy);
  return copy.innerHTML;
}

// linkAddress completes what was typed to a full address, or returns null for another kind of address.
function linkAddress(input) {
  const v = input.replace(/\s/g, '');
  if (/^(https?:\/\/|mailto:)/i.test(v)) return v;
  if (/^[a-z][a-z0-9+.-]*:/i.test(v) || !v.includes('.')) return null;
  return v.includes('@') && !v.includes('/') ? `mailto:${v}` : `https://${v}`;
}

export function enhanceText(section, ctx) {
  const prose = $('.prose', section);
  const id = Number(section.dataset.blockId);
  const key = `text:${id}`;
  const path = `/api/blocks/${id}`;
  prose.contentEditable = 'true';
  prose.setAttribute('role', 'textbox');
  prose.setAttribute('aria-multiline', 'true');
  prose.setAttribute('aria-label', 'Text');
  prose.dataset.placeholder = 'Text eingeben …';

  const source = h('pre', { class: 'source', hidden: true, tabindex: '0', 'aria-label': 'HTML des Textes' });
  const showSource = async () => {
    if (source.hidden) return;
    const page = await ctx.data();
    const html = page.blocks.find((b) => b.id === id)?.data.html || '';
    source.textContent = html.replace(/<\/(p|h2|h3|h4|li|ul|ol)>|<br>|<ul>|<ol>/g, '$&\n') || '(leer)';
  };

  let timer;
  const body = () => ({ data: { html: cleanHTML(prose) } });
  const flush = async () => {
    clearTimeout(timer);
    timer = undefined;
    if (!(await save(key, 'PATCH', path, body(), section))) return;
    ctx.touched();
    await showSource().catch((err) => ctx.fail(err));
  };
  prose.addEventListener('input', () => {
    // Text typed into an empty box has no paragraph: a heading would then take every line with it.
    if (prose.firstChild?.nodeType === 3) document.execCommand('formatBlock', false, 'p');
    track(key, 'PATCH', path, body(), section); // into localStorage at once: survives a crash
    clearTimeout(timer);
    timer = setTimeout(flush, 800);
  });
  prose.addEventListener('blur', () => { if (timer) flush(); });
  prose.addEventListener('paste', (e) => {
    e.preventDefault();
    document.execCommand('insertText', false, (e.clipboardData || window.clipboardData).getData('text/plain'));
  });

  // A select and a dialog take the focus away: keep the last selection inside the text.
  let saved;
  const style = h('select', { class: 'field', 'aria-label': 'Absatzformat' }, STYLES.map(([v, l]) => h('option', { value: v }, l)));
  const remember = () => {
    if (!prose.isConnected) { document.removeEventListener('selectionchange', remember); return; }
    const sel = getSelection();
    if (!sel.rangeCount || !prose.contains(sel.anchorNode)) return;
    saved = sel.getRangeAt(0).cloneRange();
    const at = sel.anchorNode.nodeType === 1 ? sel.anchorNode : sel.anchorNode.parentElement;
    style.value = at.closest('h2, h3, h4')?.tagName.toLowerCase() || 'p';
    unlink.hidden = !at.closest('a');
  };
  document.addEventListener('selectionchange', remember);
  const restore = () => {
    const range = saved?.cloneRange();
    prose.focus();
    if (!range) return;
    getSelection().removeAllRanges();
    getSelection().addRange(range);
  };
  const run = (name, arg) => {
    restore();
    document.execCommand(name, false, arg);
    const { anchorNode, anchorOffset, focusNode, focusOffset } = getSelection();
    tidy(prose);
    $$('[style]', prose).forEach((n) => n.removeAttribute('style')); // the content security policy refuses them anyway
    if (anchorNode?.isConnected && focusNode?.isConnected) getSelection().setBaseAndExtent(anchorNode, anchorOffset, focusNode, focusOffset);
    prose.dispatchEvent(new Event('input'));
  };
  style.addEventListener('change', () => run('formatBlock', style.value));

  const tool = (label, title, fn) => {
    const b = h('button', { type: 'button', class: 'tool', title }, label);
    b.addEventListener('mousedown', (e) => e.preventDefault()); // keep the selection in the text
    b.addEventListener('click', fn);
    return b;
  };
  const link = async () => {
    restore();
    const typed = await askText('Link einfügen', 'Adresse (z. B. www.beispiel.de oder name@beispiel.de)', '', 'Einfügen');
    if (!typed) return;
    const url = linkAddress(typed);
    if (!url) { toast('Das ist keine Web- oder E-Mail-Adresse.', { error: true }); return; }
    restore();
    // Without a selection createLink does nothing: insert the address itself as the link text.
    if (getSelection().isCollapsed) run('insertHTML', h('a', { href: url }, typed).outerHTML);
    else run('createLink', url);
  };

  const unlink = tool('Link entfernen', 'Link entfernen, der Text bleibt', () => {
    const node = saved?.startContainer;
    const a = (node?.nodeType === 1 ? node : node?.parentElement)?.closest('a');
    if (!a) return;
    saved = document.createRange();
    saved.selectNodeContents(a);
    run('unlink');
    unlink.hidden = true;
  });
  unlink.hidden = true;

  const view = h('button', { type: 'button', class: 'tool', 'aria-pressed': 'false' }, 'HTML anzeigen');
  view.addEventListener('click', async () => {
    source.hidden = !source.hidden;
    view.setAttribute('aria-pressed', String(!source.hidden));
    if (timer) await flush();
    else await showSource().catch((err) => ctx.fail(err));
  });

  const bar = h('div', { class: 'text-tools', role: 'toolbar', 'aria-label': 'Textformat' },
    style,
    tool(h('strong', {}, 'Fett'), 'Fett (Strg+B)', () => run('bold')),
    tool(h('em', {}, 'Kursiv'), 'Kursiv (Strg+I)', () => run('italic')),
    tool(h('u', {}, 'Unterstrichen'), 'Unterstrichen (Strg+U)', () => run('underline')),
    tool('• Aufzählung', 'Liste mit Punkten', () => run('insertUnorderedList')),
    tool('1. Nummerierung', 'Liste mit Nummern', () => run('insertOrderedList')),
    tool('Link', 'Link einfügen', link),
    unlink,
    view);
  prose.before(bar);
  prose.after(source);
}
