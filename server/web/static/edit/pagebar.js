// The bar at the top of the page in edit mode: title, visibility, tree, move, delete and the links to the other tools.

import { $, h, toast } from './ui.js';
import { api } from './api.js';
import { save, hasUnsaved } from './draft.js';
import { chooseFiles, uploadPhotos } from './photos.js';
import { moveDialog, deleteDialog } from './tree.js';

export function pageBar(ctx, page) {
  const isRoot = page.id === 1;
  const bar = h('div', { class: 'page-bar', role: 'region', 'aria-label': 'Seite bearbeiten' });

  if (!isRoot) {
    const title = h('input', { type: 'text', class: 'field page-title', value: page.title, 'aria-label': 'Titel der Seite', required: true });
    title.addEventListener('input', () => title.classList.toggle('unsaved', false));
    title.addEventListener('change', async () => {
      if (!title.value.trim()) { title.value = page.title; return; }
      const r = await save('title', 'PATCH', `/api/pages/${ctx.pageId}`, { title: title.value.trim() }, title);
      if (r) await ctx.refresh();
    });
    const visible = h('input', { type: 'checkbox', role: 'switch' });
    visible.checked = page.visible;
    visible.addEventListener('change', async () => {
      const r = await save('visible', 'PATCH', `/api/pages/${ctx.pageId}`, { visible: visible.checked }, visible.parentElement);
      if (r) await ctx.refresh();
    });
    const cover = chooseFiles(false, async (files) => {
      const res = await uploadPhotos(ctx, files, 'custom');
      if (res?.photos.length) {
        try {
          await api('PATCH', `/api/pages/${ctx.pageId}`, { cover_photo_id: res.photos[0].id });
          toast('Titelbild gesetzt.');
        } catch (err) { ctx.fail(err); }
      }
    });
    bar.append(
      h('label', { class: 'bar-field' }, 'Titel ', title),
      h('label', { class: 'bar-switch' }, visible, ' Sichtbar'),
      h('button', { type: 'button', class: 'button button--plain', onclick: () => cover.click() }, 'Eigenes Titelbild hochladen'), cover,
      h('button', { type: 'button', class: 'button button--plain', onclick: () => moveDialog(ctx) }, 'Verschieben nach …'),
      h('button', { type: 'button', class: 'button button--danger', onclick: () => deleteDialog(ctx) }, 'Löschen'));
  }
  bar.append(
    h('button', { type: 'button', class: 'button button--plain', id: 'tree-toggle', 'aria-controls': 'tree-panel', onclick: () => ctx.setTree() }, 'Seiten'),
    h('a', { class: 'button button--plain', href: '/bearbeiten/papierkorb' }, 'Papierkorb'),
    h('a', { class: 'button button--plain', href: '/bearbeiten/besucher' }, 'Besucher'),
    h('a', { class: 'button button--plain', href: '/bearbeiten/benutzer' }, 'Benutzer'),
    h('a', { class: 'button button--plain', href: '/bearbeiten/konto' }, 'Mein Konto'),
    h('button', { type: 'button', class: 'button button--plain', onclick: ctx.logout }, 'Abmelden'),
    h('span', { id: 'edit-status', class: 'edit-status', role: 'status', 'aria-live': 'polite' }),
    h('button', { type: 'button', class: 'button button--danger', id: 'draft-discard', hidden: !hasUnsaved(), onclick: () => ctx.discardDraft() }, 'Ungespeichertes verwerfen'));
  return bar;
}
