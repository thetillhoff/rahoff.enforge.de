// Edit controls for the blocks of a page: text, grid, card, banner and the shared block bar.

import { $, $$, h, toast, askText } from './ui.js';
import { api, upload } from './api.js';
import { save, track } from './draft.js';
import { enhancePhotosBlock, chooseFiles } from './photos.js';

const LABELS = { banner: 'Banner', text: 'Text', photos: 'Fotos', grid: 'Raster', card: 'Karte' };
const ADDABLE = [['text', 'Text'], ['banner', 'Banner'], ['photos', 'Fotos'], ['grid', 'Raster'], ['card', 'Karte']];

export function enhanceBlocks(main, ctx) {
  const anchor = $('.inquiry', main);
  const container = h('div', { class: 'blocks' });
  anchor.before(container);
  for (const section of $$('section.block', main)) container.append(section);
  for (const section of $$('section.block', container)) enhanceBlock(section, ctx);

  window.Sortable.create(container, {
    handle: '.block-handle', animation: 150, ghostClass: 'drag-ghost',
    onEnd: () => saveOrder(container, ctx),
  });
  container.after(addBlockControl(ctx));
}

function blockIDs(container) {
  return $$('section.block', container).map((s) => Number(s.dataset.blockId));
}

async function saveOrder(container, ctx) {
  await save('order:blocks', 'POST', `/api/pages/${ctx.pageId}/blocks/order`, { ids: blockIDs(container) }, container);
}

function addBlockControl(ctx) {
  const select = h('select', { 'aria-label': 'Blocktyp', class: 'field' }, ADDABLE.map(([v, l]) => h('option', { value: v }, l)));
  const button = h('button', { type: 'button', class: 'button button--plain' }, 'Block hinzufügen');
  button.addEventListener('click', async () => {
    try {
      const data = select.value === 'card' ? { page_id: ctx.pageId } : {};
      await api('POST', `/api/pages/${ctx.pageId}/blocks`, { type: select.value, data });
      await ctx.refresh();
    } catch (err) {
      ctx.fail(err);
    }
  });
  return h('div', { class: 'add-block' }, select, button);
}

function enhanceBlock(section, ctx) {
  const type = section.dataset.blockType;
  const extra = [];
  const bar = h('div', { class: 'block-bar' },
    h('button', { type: 'button', class: 'block-handle', 'aria-label': `${LABELS[type]}-Block verschieben (ziehen)`, title: 'Zum Verschieben ziehen' }, '⠿'),
    h('button', { type: 'button', class: 'link-button', 'data-act': 'up', 'aria-label': 'Block nach oben' }, '↑'),
    h('button', { type: 'button', class: 'link-button', 'data-act': 'down', 'aria-label': 'Block nach unten' }, '↓'),
    h('span', { class: 'block-label' }, LABELS[type]),
    h('span', { class: 'block-extra' }),
    h('button', { type: 'button', class: 'link-button', 'data-act': 'remove' }, 'Entfernen'));
  section.prepend(bar);
  const extras = $('.block-extra', bar);

  bar.addEventListener('click', async (e) => {
    const act = e.target.dataset && e.target.dataset.act;
    if (act === 'up' || act === 'down') {
      const sib = act === 'up' ? section.previousElementSibling : section.nextElementSibling;
      if (!sib) return;
      act === 'up' ? sib.before(section) : sib.after(section);
      section.querySelector(`[data-act="${act}"]`)?.focus();
      saveOrder(section.parentElement, ctx);
    } else if (act === 'remove') {
      await removeBlock(section, ctx);
    }
  });

  if (type === 'text') enhanceText(section, ctx);
  else if (type === 'grid') enhanceGrid(section, ctx, extras);
  else if (type === 'card') enhanceCard(section, ctx);
  else if (type === 'banner') enhanceBanner(section, ctx);
  else if (type === 'photos') enhancePhotosBlock(section, ctx, extras);
}

async function removeBlock(section, ctx) {
  const id = Number(section.dataset.blockId);
  try {
    await api('DELETE', `/api/blocks/${id}`);
    toast('Block in den Papierkorb verschoben.', {
      action: 'Rückgängig',
      onAction: async () => {
        try {
          await api('POST', `/api/trash/block/${id}/restore`);
          await ctx.refresh();
        } catch (err) { ctx.fail(err); }
      },
    });
    await ctx.refresh();
  } catch (err) {
    ctx.fail(err);
  }
}

// ---- text

function cleanHTML(el) {
  const copy = el.cloneNode(true);
  const rename = (node, tag) => {
    const n = document.createElement(tag);
    while (node.firstChild) n.append(node.firstChild);
    node.replaceWith(n);
  };
  copy.querySelectorAll('b').forEach((n) => rename(n, 'strong'));
  copy.querySelectorAll('i').forEach((n) => rename(n, 'em'));
  copy.querySelectorAll('div').forEach((n) => rename(n, 'p'));
  copy.querySelectorAll('span').forEach((n) => n.replaceWith(...n.childNodes));
  return copy.innerHTML;
}

function enhanceText(section, ctx) {
  const prose = $('.prose', section);
  const id = Number(section.dataset.blockId);
  const key = `text:${id}`;
  const path = `/api/blocks/${id}`;
  prose.contentEditable = 'true';
  prose.setAttribute('role', 'textbox');
  prose.setAttribute('aria-multiline', 'true');
  prose.setAttribute('aria-label', 'Text');
  prose.dataset.placeholder = 'Text eingeben …';

  let timer;
  const body = () => ({ data: { html: cleanHTML(prose) } });
  const flush = () => { clearTimeout(timer); save(key, 'PATCH', path, body(), section).then((r) => r && ctx.touched()); };
  prose.addEventListener('input', () => {
    track(key, 'PATCH', path, body(), section); // into localStorage at once: survives a crash
    clearTimeout(timer);
    timer = setTimeout(flush, 800);
  });
  prose.addEventListener('blur', () => { if (timer) flush(); });
  prose.addEventListener('paste', (e) => {
    e.preventDefault();
    document.execCommand('insertText', false, (e.clipboardData || window.clipboardData).getData('text/plain'));
  });

  const cmd = (name, arg) => () => { prose.focus(); document.execCommand(name, false, arg); prose.dispatchEvent(new Event('input')); };
  const tool = (label, title, fn) => {
    const b = h('button', { type: 'button', class: 'tool', 'aria-label': title, title }, label);
    b.addEventListener('mousedown', (e) => e.preventDefault()); // keep the selection in the text
    b.addEventListener('click', fn);
    return b;
  };
  const link = async () => {
    const sel = getSelection();
    const range = sel.rangeCount ? sel.getRangeAt(0).cloneRange() : null;
    const url = await askText('Link einfügen', 'Adresse (https://… oder mailto:…)', 'https://', 'Einfügen');
    if (!url) return;
    if (!/^(https?:\/\/|mailto:)/i.test(url)) { toast('Die Adresse muss mit https://, http:// oder mailto: beginnen.', { error: true }); return; }
    prose.focus();
    if (range) { sel.removeAllRanges(); sel.addRange(range); }
    document.execCommand('createLink', false, url);
    prose.dispatchEvent(new Event('input'));
  };
  const bar = h('div', { class: 'text-tools', role: 'toolbar', 'aria-label': 'Textformat' },
    tool('Überschrift', 'Überschrift', cmd('formatBlock', 'h2')),
    tool('Absatz', 'Normaler Absatz', cmd('formatBlock', 'p')),
    tool('Fett', 'Fett', cmd('bold')),
    tool('Kursiv', 'Kursiv', cmd('italic')),
    tool('Liste', 'Aufzählung', cmd('insertUnorderedList')),
    tool('Link', 'Link einfügen', link));
  prose.before(bar);
}

// ---- grid

const SOURCES = [['children', 'Alle Unterseiten (automatisch)'], ['picked', 'Seiten selbst auswählen'], ['photos', 'Fotos dieser Seite']];

function radioGroup(name, legend, options, current, onChange) {
  const set = h('fieldset', { class: 'choice' }, h('legend', {}, legend));
  for (const [value, label] of options) {
    const input = h('input', { type: 'radio', name, value: String(value) });
    if (String(value) === String(current)) input.checked = true;
    input.addEventListener('change', () => onChange(value));
    set.append(h('label', { class: 'choice-item' }, input, ' ', label));
  }
  return set;
}

function preview(kind, d) {
  const tiles = Array.from({ length: 6 }, (_, i) => h('div', { class: 'tile' }, String(i + 1)));
  const cls = kind === 'desktop' ? `grid preview preview-desktop grid--d${d.desktop} grid--${d.align}` : `grid preview preview-phone grid--p${d.phone} grid--${d.align}`;
  return h('div', { class: 'preview-box preview-box--' + kind }, h('p', { class: 'preview-label' }, kind === 'desktop' ? 'So sieht es am Computer aus' : 'So sieht es am Handy aus'),
    h('ul', { class: cls }, tiles.map((t) => h('li', {}, t))));
}

function enhanceGrid(section, ctx, extras) {
  const id = Number(section.dataset.blockId);
  const toggle = h('button', { type: 'button', class: 'link-button', 'aria-expanded': 'false' }, 'Einstellungen');
  extras.append(toggle);
  const panel = h('div', { class: 'settings', hidden: true });
  section.append(panel);

  async function build() {
    const page = await ctx.data();
    const block = page.blocks.find((b) => b.id === id);
    const d = { desktop: 3, phone: 2, align: 'left', source: 'children', page_ids: [], ...block.data };
    d.page_ids ||= [];
    panel.replaceChildren();
    const previews = h('div', { class: 'previews' });
    const draw = () => previews.replaceChildren(preview('desktop', d), preview('phone', d));
    const change = (patch) => {
      Object.assign(d, patch);
      draw();
      save(`block:${id}`, 'PATCH', `/api/blocks/${id}`, { data: d }, section).then((r) => r && ctx.refresh({ keepOpen: id }));
    };
    panel.append(
      radioGroup(`d-${id}`, 'Nebeneinander am Computer', [[2, '2'], [3, '3'], [4, '4']], d.desktop, (v) => change({ desktop: Number(v) })),
      radioGroup(`p-${id}`, 'Nebeneinander am Handy', [[1, '1'], [2, '2']], d.phone, (v) => change({ phone: Number(v) })),
      radioGroup(`a-${id}`, 'Ausrichtung', [['left', 'links'], ['center', 'zentriert']], d.align, (v) => change({ align: v })),
      radioGroup(`s-${id}`, 'Inhalt', SOURCES, d.source, (v) => change({ source: v })),
      previews);
    draw();
    if (d.source === 'picked') {
      const list = h('fieldset', { class: 'choice picked' }, h('legend', {}, 'Seiten im Raster'));
      for (const p of await ctx.flatTree()) {
        const input = h('input', { type: 'checkbox', value: String(p.id) });
        input.checked = d.page_ids.includes(p.id);
        input.addEventListener('change', () => {
          const ids = new Set(d.page_ids);
          input.checked ? ids.add(p.id) : ids.delete(p.id);
          change({ page_ids: [...ids] });
        });
        list.append(h('label', { class: 'choice-item' }, input, ' ', p.path));
      }
      panel.append(list);
    }
  }

  const open = async (on) => {
    panel.hidden = !on;
    toggle.setAttribute('aria-expanded', String(on));
    if (on) await build();
  };
  toggle.addEventListener('click', () => open(panel.hidden));
  if (ctx.keepOpen === id) open(true);
  if (!$('ul', section)) section.append(h('p', { class: 'hint' }, 'Noch keine Einträge im Raster.'));
}

// ---- card

function enhanceCard(section, ctx) {
  const id = Number(section.dataset.blockId);
  const select = h('select', { class: 'field', 'aria-label': 'Seite für die Karte' });
  section.append(h('label', { class: 'inline-field' }, 'Seite: ', select));
  (async () => {
    const [page, pages] = await Promise.all([ctx.data(), ctx.flatTree()]);
    const current = page.blocks.find((b) => b.id === id)?.data.page_id;
    for (const p of pages) select.append(h('option', { value: p.id, selected: p.id === current }, p.path));
  })();
  select.addEventListener('change', () =>
    save(`block:${id}`, 'PATCH', `/api/blocks/${id}`, { data: { page_id: Number(select.value) } }, section).then((r) => r && ctx.refresh()));
}

// ---- banner

function enhanceBanner(section, ctx) {
  const id = Number(section.dataset.blockId);
  const fig = $('figure.banner', section);
  const controls = h('div', { class: 'banner-tools' });
  section.append(controls);
  (async () => {
    const page = await ctx.data();
    const block = page.blocks.find((b) => b.id === id);
    const data = { photo_id: 0, caption: '', ...block.data };
    const patch = async (p) => {
      Object.assign(data, p);
      const r = await save(`block:${id}`, 'PATCH', `/api/blocks/${id}`, { data }, section);
      if (r) await ctx.refresh();
    };

    const files = chooseFiles(false, async (picked) => {
      try {
        const res = await upload(`/api/pages/${ctx.pageId}/photos?role=custom`, picked);
        ctx.reportUpload(res);
        if (res.photos.length) await patch({ photo_id: res.photos[0].id });
      } catch (err) { ctx.fail(err); }
    });
    const gallery = page.photos.filter((p) => p.role === 'gallery');
    const select = h('select', { class: 'field', 'aria-label': 'Foto aus der Galerie wählen' },
      h('option', { value: '' }, 'Foto aus der Galerie …'),
      gallery.map((p, i) => h('option', { value: p.id }, `Foto ${i + 1}`)));
    select.addEventListener('change', () => select.value && patch({ photo_id: Number(select.value) }));
    const caption = h('input', { type: 'text', class: 'field', value: data.caption, 'aria-label': 'Bildunterschrift', placeholder: 'Bildunterschrift (optional)' });
    caption.addEventListener('change', () => patch({ caption: caption.value }));

    controls.append(
      h('button', { type: 'button', class: 'button button--plain', onclick: () => files.click() }, data.photo_id ? 'Anderes Foto hochladen' : 'Foto hochladen'),
      files, select, caption);
    if (!fig) controls.append(h('p', { class: 'hint' }, 'Noch kein Foto im Banner.'));
    else if (Number(fig.dataset.maxW) < 1600) {
      controls.append(h('p', { class: 'hint hint--warn' }, 'Das Foto ist für ein Banner zu klein (unter 1600 Pixel Breite). Bitte das Original hochladen.'));
    }
  })();
}
