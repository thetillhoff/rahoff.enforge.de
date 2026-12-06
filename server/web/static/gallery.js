// Large view of the gallery photos. Without JavaScript the photo links open the large image directly.
(() => {
  const links = Array.from(document.querySelectorAll('.gallery a.photo[data-large]'));
  if (!links.length || !window.HTMLDialogElement) return;

  const dialog = document.createElement('dialog');
  dialog.className = 'lightbox';
  dialog.setAttribute('aria-label', 'Großansicht');
  dialog.innerHTML =
    '<div class="lightbox-stage"><img alt="">' +
    '<div class="lightbox-bar">' +
    '<button type="button" data-act="prev" aria-label="Voriges Foto">←</button>' +
    '<button type="button" data-act="close">Schließen</button>' +
    '<button type="button" data-act="next" aria-label="Nächstes Foto">→</button>' +
    '</div></div>';
  document.body.appendChild(dialog);
  const img = dialog.querySelector('img');
  let index = 0;
  let opener = null;

  function show(i) {
    index = (i + links.length) % links.length;
    img.src = links[index].dataset.large;
    img.alt = links[index].dataset.alt || '';
  }

  links.forEach((a, i) => a.addEventListener('click', (e) => {
    e.preventDefault();
    if (document.body.classList.contains('editing')) return;
    opener = a;
    show(i);
    dialog.showModal();
  }));

  dialog.addEventListener('click', (e) => {
    const act = e.target.dataset && e.target.dataset.act;
    if (act === 'prev') show(index - 1);
    else if (act === 'next') show(index + 1);
    else if (act === 'close' || e.target === dialog) dialog.close();
  });
  dialog.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowLeft') show(index - 1);
    else if (e.key === 'ArrowRight') show(index + 1);
  });
  dialog.addEventListener('close', () => { if (opener) opener.focus(); });
})();
