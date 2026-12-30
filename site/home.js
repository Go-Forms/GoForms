(() => {
  'use strict';
  const $ = id => document.getElementById(id);
  const t = (ru, en) => document.documentElement.lang === 'ru' ? ru : en;
  const root = document.documentElement;
  const theme = $('theme');
  function setTheme(mode) {
    root.dataset.theme = mode;
    theme.title = mode === 'dark' ? t('Включить светлую тему', 'Switch to light theme') :
      t('Включить тёмную тему', 'Switch to dark theme');
    theme.setAttribute('aria-label', theme.title);
  }
  let preference;
  try { preference = localStorage.getItem('goforms-theme'); } catch { /* local files may deny storage */ }
  setTheme(preference || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'));
  theme.onclick = () => {
    setTheme(root.dataset.theme === 'dark' ? 'light' : 'dark');
    try { localStorage.setItem('goforms-theme', root.dataset.theme); } catch { /* keep this tab's preference */ }
  };

  let clear;
  function feedback(message) {
    clearTimeout(clear);
    $('feedback').textContent = message;
    clear = setTimeout(() => { $('feedback').textContent = ''; }, 2500);
  }
  for (const button of document.querySelectorAll('button[data-copy]')) {
    button.addEventListener('click', async () => {
      const code = button.closest('.install, .code').querySelector('code');
      try {
        await navigator.clipboard.writeText(code.textContent);
      } catch {
        const selection = window.getSelection();
        selection.selectAllChildren(code);
        let copied = false;
        try { copied = document.execCommand('copy'); } catch { /* manual copy below */ }
        if (!copied) { feedback(t('Текст выделен. Нажмите Ctrl+C.', 'Text selected. Press Ctrl+C.')); return; }
        selection.removeAllRanges();
      }
      feedback(t('Скопировано', 'Copied'));
    });
  }

  const preview = document.querySelector('.preview');
  const dialog = $('detail');
  function enlarge(e) {
    if (!dialog.showModal) return;
    e.preventDefault();
    if (!dialog.querySelector('img')) dialog.appendChild(preview.querySelector('img').cloneNode());
    dialog.showModal();
  }
  preview.addEventListener('click', enlarge);
  $('zoom').addEventListener('click', enlarge);
  dialog.addEventListener('click', e => { if (e.target === dialog) dialog.close(); });

  $('greeting').addEventListener('submit', event => {
    event.preventDefault();
    const text = $('name').value.trim();
    $('result').textContent = text ? t('Здравствуйте, ', 'Hello, ') + text + '!' :
      t('Сначала введите имя', 'Enter your name first');
    if (!text) $('name').focus();
  });
})();
