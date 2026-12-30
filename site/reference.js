// One document, one set of anchors. Keep the written chapters available
// without scripts. Create the longer API sections only when opened.
(() => {
  'use strict';
  const $ = id => document.getElementById(id);
  const en = document.documentElement.lang === 'en';
  const tr = (ru, english) => en ? english : ru;
  const content = $('content');
  const input = $('query');
  const nav = $('catalog');
  const outline = $('outline');
  const matches = $('matches');
  const browse = $('browse');
  const language = $('language');
  const docTitle = document.title;
  const esc = s => String(s).replace(/[&<>"']/g, ch =>
    ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[ch]));
  const link = (href, label = href) => '<a href="#' + esc(href) + '">' + esc(label) + '</a>';
  const fullName = name => name === 'Package' ? tr('Пакет goforms', 'Package goforms') : name;
  const links = names => '<div class="jump-list">' + names.map(n => link(n, fullName(n))).join('') + '</div>';
  const note = html => '<div class="note">' + html + '</div>';
  const compact = str => str.replace(/\s+/g, ' ').trim();

  const theme = $('theme');
  function setTheme(mode) {
    document.documentElement.dataset.theme = mode;
    theme.title = mode === 'dark' ? tr('Включить светлую тему', 'Switch to light theme') : tr('Включить тёмную тему', 'Switch to dark theme');
    theme.setAttribute('aria-label', theme.title);
  }
  let preference;
  try { preference = localStorage.getItem('goforms-theme'); } catch { /* local files may deny storage */ }
  setTheme(preference || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'));
  theme.onclick = () => {
    const mode = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
    setTheme(mode);
    try { localStorage.setItem('goforms-theme', mode); } catch { /* keep this tab's preference */ }
  };

  function showCatalog(open) {
    nav.classList.toggle('open', open);
    browse.setAttribute('aria-expanded', String(open));
  }
  browse.onclick = () => showCatalog(!nav.classList.contains('open'));

  function highlight(source) {
    const pattern = /\/\/[^\n]*|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|\x60[^\x60]*\x60|\b(?:package|var|const|import|return|type|struct|func|range|for|defer|if|else|switch|case|break|continue|go|map|nil|true|false|goforms)\b|\b\d+(?:\.\d+)?\b/g;
    let html = '', last = 0;
    for (const match of source.matchAll(pattern)) {
      const token = match[0];
      const cls = token.startsWith('//') ? 'comment' : /^["'\x60]/.test(token) ? 'lit' :
        /^\d/.test(token) ? 'num' : token === 'goforms' ? 'pkg' : 'kw';
      html += esc(source.slice(last, match.index)) + '<span class="' + cls + '">' + esc(token) + '</span>';
      last = match.index + token.length;
    }
    return html + esc(source.slice(last));
  }

  const chapters = [...document.querySelectorAll('#guide > section')].map(section => ({
    href: section.id, title: compact(section.querySelector('h2').textContent),
    group: section.dataset.group, text: compact(section.textContent)
  }));
  if (!window.GoFormsAPI || typeof createReference !== 'function') {
    input.disabled = true;
    input.placeholder = tr('Поиск по тексту — Ctrl+F', 'Find on this page with Ctrl+F');
    $('types').textContent = tr('Не найден индекс. Скопируйте папку site целиком или выполните go generate . из корня GoForms.',
      'Missing API index. Copy the entire site directory or run go generate . from the GoForms checkout.');
    return;
  }
  const {types, examples} = window.GoFormsAPI;
  const {examplesByType, membersByType, memberExamples, groups, equivalents, search, valid} =
    createReference(window.GoFormsAPI, chapters);

  const sources = [];
  function block(code, label = 'Go', body = '') {
    const id = sources.push({code, body}) - 1;
    const tabs = body ? '<button data-mode="code" aria-pressed="true">' + tr('Программа', 'Program') + '</button>' +
      '<button data-mode="body" aria-pressed="false">' + tr('Фрагмент', 'Snippet') + '</button>' : '<span>' + esc(label) + '</span>';
    return '<div class="source" data-source="' + id + '"><div class="source-head">' + tabs +
      '<button data-copy type="button">' + tr('Копировать', 'Copy') + '</button></div><pre tabindex="0"><code>' +
      (label === 'Go' ? highlight(code) : esc(code)) + '</code></pre></div>';
  }

  let clearNotice;
  function notice(message) {
    clearTimeout(clearNotice);
    $('feedback').textContent = message;
    clearNotice = setTimeout(() => { $('feedback').textContent = ''; }, 2500);
  }
  async function copy(element) {
    try {
      await navigator.clipboard.writeText(element.textContent);
    } catch {
      const selection = window.getSelection();
      selection.selectAllChildren(element);
      let copied = false;
      try { copied = document.execCommand('copy'); } catch { /* manual copy below */ }
      if (!copied) { notice(tr('Код выделен. Нажмите Ctrl+C.', 'Code selected. Press Ctrl+C.')); return; }
      selection.removeAllRanges();
    }
    notice(tr('Код скопирован', 'Code copied'));
  }
  content.addEventListener('click', event => {
    const button = event.target.closest('.source button, figure.code button');
    if (!button) return;
    const figure = button.closest('figure.code');
    if (figure) { copy(figure.querySelector('pre')); return; }
    const box = button.closest('[data-source]');
    const code = box.querySelector('code');
    if (button.hasAttribute('data-copy')) { copy(code); return; }
    code.innerHTML = highlight(sources[box.dataset.source][button.dataset.mode]);
    box.querySelectorAll('[data-mode]').forEach(b => b.setAttribute('aria-pressed', String(b === button)));
  });
  for (const figure of document.querySelectorAll('figure.code')) {
    if (!figure.querySelector('pre')) continue;
    const caption = figure.querySelector('figcaption') || figure.insertBefore(document.createElement('figcaption'), figure.firstChild);
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = tr('Копировать', 'Copy');
    caption.appendChild(button);
    figure.querySelector('pre').tabIndex = 0;
  }
  $('equivalents').innerHTML = '<table><thead><tr><th>WinForms</th><th>GoForms</th></tr></thead><tbody>' +
    equivalents.map(([name, href, task]) => '<tr><td><code>' + esc(name) + '</code></td><td>' +
      link(href) + '<br>' + esc(task) + '</td></tr>').join('') + '</tbody></table>';

  function examplesList(ids) {
    return '<div class="choices">' + ids.map(id => '<a href="#recipe/' + esc(id) + '"><b>' +
      esc(examples[id].title) + '</b><small>' + esc(id.split('_')[0]) + '</small></a>').join('') + '</div>';
  }
  function recipe(id) {
    const {code, body} = examples[id];
    const name = id.split('_')[0];
    const owner = types[name] ? name : 'Package';
    const used = Object.keys(types).filter(n => n !== owner &&
      (body.includes('goforms.New' + n + '(') || body.includes('goforms.' + n)));
    return links([owner, ...used].slice(0, 7)) + block(code, 'Go', body) +
      '<p class="subtle">' + tr(
        'Сохраните программу в <code>main.go</code> или вставьте фрагмент между созданием <code>form</code> и вызовом <code>goforms.Run(form)</code>. Импорты есть в полной программе.',
        'Save the program as <code>main.go</code> or insert the snippet between creating <code>form</code> and calling <code>goforms.Run(form)</code>. See the full program for imports.') +
      ' ' + link('start', tr('Как запустить', 'How to run')) + '</p>' +
      '<details class="cli"><summary>' + tr('Создать пример из исходников GoForms', 'Create the example from the GoForms repository') +
      '</summary><p>' + tr('Выполните из корневой папки GoForms. Если папка уже занята, измените имя в обеих командах.',
        'Run in the repository root. If the destination already exists, change both paths.') + '</p>' +
      block('go run ./cmd/goforms example ' + id + ' ./work/' + id + '\ngo run ./work/' + id, tr('Терминал', 'Terminal')) + '</details>';
  }

  const composites = new Set(('CheckedListBox DataGridView DomainUpDown ListBox ListView MonthCalendar ' +
    'NumericUpDown RadioButton RichTextBox SplitContainer Splitter TabControl ToolStrip TreeView ViewContainer').split(' '));
  const selectionControls = new Set(['ListBox', 'ListView', 'TreeView', 'DataGridView']);
  const inputEvent = /^(Click|DoubleClick|Mouse|Key|GotFocus|LostFocus)/;
  const variables = {
    DataGridView: 'grid', BindingSource: 'source', TextBox: 'textBox', ControlEvents: 'button',
    ControlBase: 'button', ComboBox: 'combo', ListBox: 'list', Timer: 'timer', Form: 'form'
  };

  function signature(name, m) {
    const start = link(name + '.' + m.name, m.name);
    const rest = esc(m.sig.slice(m.name.length)).replace(/\b[A-Z][A-Za-z0-9_]*\b/g,
      word => valid(word) && types[word] ? link(word) : word);
    return '<code id="' + esc(name + '.' + m.name) + '">' + start + rest + '</code>';
  }
  function handler(name, m) {
    if (composites.has(name) && m.owner === 'ControlEvents' && inputEvent.test(m.name) &&
        !(name === 'DataGridView' && m.name === 'MouseUp') &&
        !(selectionControls.has(name) && /^(KeyDown|KeyUp|KeyPress|GotFocus|LostFocus)$/.test(m.name))) {
      return '<p>' + tr('Ввод обрабатывают вложенные виджеты. Проверьте собственные события этого элемента.', 'Embedded widgets handle input. Check this control’s own events.') + '</p>';
    }
    const variable = variables[name] || name[0].toLowerCase() + name.slice(1);
    const pointer = m.arg.startsWith('*');
    const arg = (pointer ? '*' : '') + 'goforms.' + m.arg.replace(/^\*/, '');
    const code = variable + '.' + m.name + '.Handle(func(sender any, e ' + arg +
      ') {\n\t' + (m.name.startsWith('PreviewKey') ? tr('// e.Handled = true останавливает событие', '// e.Handled = true stops the event') :
      pointer ? tr('// e.Cancel = true отменяет действие', '// e.Cancel = true cancels the action') : tr('// Ваш код', '// Your code')) + '\n})';
    return '<details' + ((name === 'Button' && m.name === 'Click') ? ' open' : '') +
      '><summary>' + tr('Обработчик ', 'Handle ') + esc(m.name) + '</summary>' + block(code) + '</details>';
  }
  function apiLine(name, items) {
    const primary = items[0];
    const ids = [...new Set(items.flatMap(m => memberExamples(name, m.name)))];
    const sampleLinks = ids.slice(0, 3)
      .map(id => link('recipe/' + id, examples[id].title));
    const see = sampleLinks.length ? '<p class="member-examples">' +
      (sampleLinks.length === 1 ? tr('Пример · ', 'Example · ') : tr('Примеры · ', 'Examples · ')) + sampleLinks.join(' · ') + '</p>' : '';
    const from = primary.owner === name ? '' :
      '<p class="from">' + tr('Из ', 'From ') + link(primary.owner + '.' + primary.name, primary.owner) + '</p>';
    return '<div class="api-line">' +
      items.map(m => signature(name, m)).join('') +
      items.map(m => '<p>' + esc(m.desc) + '</p>').join('') +
      (primary.kind === 'event' ? handler(name, primary) : '') + see + from + '</div>';
  }

  function memberSections(name, headings) {
    const map = membersByType[name];
    const groups = [
      ['factories', tr('Создание и функции', 'Creation and functions'), []], ['values', tr('Константы', 'Constants'), []],
      ['fields', tr('Поля', 'Fields'), []], ['properties',tr('Свойства', 'Properties'), []], ['events',tr('События', 'Events'), []],
      ['methods',tr('Методы', 'Methods'), []], ['common-props',tr('Общие свойства', 'Shared properties'), []],
      ['common-events',tr('Общие события', 'Shared events'), []], ['common-methods',tr('Общие методы', 'Shared methods'), []]
    ];
    const consumed = new Set();
    for (const m of map.values()) {
      if (consumed.has(m.name)) continue;
      const own = m.owner === name || m.owner === 'ContainerControl';
      let group;
      const items = [m];
      switch (m.kind) {
        case 'factory': case 'function': group = 0; break;
        case 'const': group = 1; break;
        case 'field': case 'var': group = 2; break;
        case 'event':
          group = own || (name === 'Button' && m.name === 'Click') ? 4 : 7;
          break;
        default: {
          const key = m.name.startsWith('Set') ? m.name.slice(3) : m.name;
          const getter = map.get(key);
          const setter = map.get('Set' + key);
          if (getter?.sig.startsWith(key + '() ') && setter) {
            items.splice(0, 1, getter, setter);
            consumed.add(getter.name);
            consumed.add(setter.name);
            group = own ? 3 : 6;
          } else {
            group = own ? 5 : 8;
          }
        }
      }
      groups[group][2].push(items);
    }
    let html = '';
    for (const [id, label, rows] of groups) {
      if (!rows.length) continue;
      const anchor = name + '--' + id;
      headings.push({id: anchor, title: label});
      html += '<h4 id="' + anchor + '">' + label + '</h4>';
      if (id === 'common-events' && composites.has(name)) {
        html += note(tr('У составного элемента ввод могут получать дочерние виджеты. Используйте собственные события элемента, если они доступны.', 'Child widgets may receive mouse and keyboard events. Prefer control-specific events when available.'));
      }
      html += '<div class="api-list">' + rows.map(row => apiLine(name, row)).join('') + '</div>';
    }
    return html;
  }

  function objectPage(name) {
    const {about, bases, kind, file} = types[name];
    const ids = examplesByType[name];
    const headings = [];
    const sections = memberSections(name, headings);
    let html = '<p>' + esc(about.use) + '</p>';
    if (name !== 'Package') {
      html += '<p class="subtle"><code>type ' + esc(name) + (kind.startsWith('[') ? '' : ' ') + esc(kind) + '</code>';
      if (bases?.length) html += tr(' · Включает ', ' · Embeds ') + bases.map(n => link(n)).join(', ');
      html += '</p>';
    }
    if (headings.length) html += '<div class="jump-list">' + headings.map(h => link(h.id, h.title)).join('') + '</div>';
    if (ids.length) html += '<h4 id="' + name + '--examples">' + tr('Примеры', 'Examples') + '</h4>' + examplesList(ids);
    html += sections;
    if (about.see) html += '<h4>' + tr('См. также', 'See also') + '</h4>' + links(about.see.split(' '));
    if (file) html += '<p class="subtle">' + tr('Исходный файл', 'Source file') + ' <code>' + esc(file) + '</code></p>';
    return html;
  }

  const entries = new Map();
  function entry(id, title, caption) {
    return '<details class="entry" id="' + esc(id) + '"><summary><b>' + esc(title) + '</b><span>' +
      esc(caption) + '</span></summary><div class="entry-body"></div></details>';
  }
  function fill(row) {
    if (row.dataset.ready) return;
    row.querySelector('.entry-body').innerHTML = row.id.startsWith('recipe/') ? recipe(row.id.slice(7)) : objectPage(row.id);
    row.dataset.ready = 'true';
  }
  function directories() {
    let list = '', programs = '', menu = '';
    let sequence = 0;
    for (const [group, names] of groups) {
      if (!names.length) continue;
      menu += '<details><summary>' + esc(group) + '</summary>' +
        names.map(n => link(n, fullName(n))).join('') + '</details>';
      list += '<h3 id="api-group-' + sequence + '">' + esc(group) + '</h3>' +
        names.map(n => entry(n, fullName(n), types[n].about.title)).join('');
      const ids = Object.keys(examples).filter(id =>
        names.includes(id.split('_')[0]) || (names.includes('MessageBoxButtons') && id.startsWith('Show')));
      if (ids.length) programs += '<h3 id="recipe-group-' + sequence + '">' + esc(group) + '</h3>' +
        ids.map(id => entry('recipe/' + id, examples[id].title, id.split('_')[0])).join('');
      sequence++;
    }
    $('api-nav').innerHTML = menu;
    $('types').innerHTML = list;
    $('recipes').innerHTML = programs;
    for (const row of content.querySelectorAll('details.entry')) {
      entries.set(row.id, row);
      row.addEventListener('toggle', () => {
        if (row.open) fill(row);
        scheduleUpdate();
      });
    }
  }

  function route() {
    try { return decodeURIComponent(location.hash.slice(1)) || 'home'; }
    catch { return ''; }
  }
  const topics = [$('home'), ...chapters.map(c => $(c.href)), $('api'), $('examples')];
  for (const chapter of topics) {
    let n = 0;
    for (const h of chapter.querySelectorAll('h3')) h.id ||= chapter.id + '-part-' + (++n);
  }
  const navLinks = new Map();
  let activeTopic;
  let activeOutline;
  let frame;
  // Width changes can reflow thousands of lines above the current chapter.
  // Keep the text at the reading edge in view, including an open API member.
  const header = document.querySelector('.ref-bar');
  let reading;
  function rememberPosition(active, top) {
    const rect = content.getBoundingClientRect();
    const at = document.elementFromPoint(rect.left + rect.width * .42, top);
    const item = at?.closest('.api-line, .source, .doc-body > section > *, .entry > summary, #home > *, .directory h3');
    const anchor = item && active.contains(item) ? item : active;
    const pos = anchor.getBoundingClientRect();
    reading = {anchor, width: rect.width, offset: pos.top - header.offsetHeight};
  }
  function restorePosition() {
    if (!reading) return;
    const width = content.getBoundingClientRect().width;
    if (width === reading.width) return;
    reading.width = width;
    if (window.scrollY === 0 || !reading.anchor.isConnected) return;
    const pos = reading.anchor.getBoundingClientRect();
    window.scrollBy(0, pos.top - header.offsetHeight - reading.offset);
  }

  function scheduleUpdate() {
    if (frame) return;
    frame = requestAnimationFrame(() => { frame = null; updateTopic(); });
  }
  function updateTopic() {
    restorePosition();
    const top = header.offsetHeight + 54;
    let active = topics[0];
    for (const section of topics) {
      if (section.getBoundingClientRect().top > top) break;
      active = section;
    }
    if (active.classList.contains('directory')) {
      for (const row of active.querySelectorAll('.entry[open]')) {
        const rect = row.getBoundingClientRect();
        if (rect.top <= top && rect.bottom > top) { active = row; break; }
      }
    }
    rememberPosition(active, top);
    if (activeTopic !== active) {
      activeTopic = active;
      const isExample = active.id.startsWith('recipe/');
      const selected = navLinks.get(isExample ? 'examples' : active.id);
      nav.querySelector('[aria-current]')?.removeAttribute('aria-current');
      if (selected) {
        selected.setAttribute('aria-current','location');
        const group = selected.closest('details');
        if (group) group.open = true;
        if (nav.clientHeight && !nav.matches(':hover')) {
          const rect = selected.getBoundingClientRect();
          const rail = nav.getBoundingClientRect();
          if (rect.top < rail.top || rect.bottom > rail.bottom) {
            nav.scrollTop += rect.top - rail.top - nav.clientHeight / 3;
          }
        }
      }
      const h = active.querySelector('h2,summary b');
      const local = [...active.querySelectorAll('h3[id],h4[id]')].map(n => [n.id, n.textContent]);
      const quick = [['start', tr('Первая форма', 'First form')], ['designer-commands', tr('Горячие клавиши', 'Shortcuts')],
        ['winforms', 'WinForms → Go'], ['api', tr('Справочник API', 'API reference')],
        ['examples', tr('Примеры программ', 'Code examples')], ['offline', tr('Без интернета', 'Offline use')]];
      outline.innerHTML = '<b>' + (local.length && h ? esc(h.textContent) : tr('Быстрый переход', 'Quick links')) +
        '</b>' + (local.length ? local : quick).map(([id,title]) => link(id,title)).join('') +
        '<hr>' + link('home', tr('↑ В начало', '↑ Back to top'));
      if (language) language.hash = (active.id === route().split('.')[0] ? route() : active.id);
      document.title = h ? compact(h.textContent) + ' · ' + docTitle : docTitle;
    }
    let current;
    for (const a of outline.querySelectorAll('a')) {
      const target = $(a.hash.slice(1));
      if (target && active.contains(target) && target !== active && target.getBoundingClientRect().top <= top) current = a;
    }
    if (activeOutline !== current) {
      activeOutline?.removeAttribute('aria-current');
      activeOutline = current;
      current?.setAttribute('aria-current', 'location');
    }
  }

  function goToTarget() {
    showCatalog(false);
    closeMatches();
    const path = route();
    const name = path.split(/\.|--/)[0];
    const row = entries.get(name);
    if (row && (valid(path) || path.startsWith(name + '--'))) {
      fill(row);
      row.open = true;
    }
    const target = $(path);
    content.querySelector('.spot')?.classList.remove('spot');
    if (!target || (!content.contains(target) && target !== content)) {
      notice(tr('Раздел не найден. Попробуйте поиск.', 'Topic not found. Try the search field.'));
      return;
    }
    const line = target.closest('.api-line');
    if (line) {
      line.classList.add('spot');
      const handler = line.querySelector('details');
      if (handler) handler.open = true;
    }
    const dest = line || target;
    const focus = dest.tagName === 'DETAILS' ? dest.querySelector('summary') : dest;
    focus.tabIndex = focus.tabIndex < 0 ? -1 : focus.tabIndex;
    focus.focus({preventScroll:true});
    reading = null;
    dest.scrollIntoView({block:'start'});
    if (language) language.hash = path;
    scheduleUpdate();
  }

  let results = [];
  let selection = -1;
  function closeMatches() {
    matches.hidden = true;
    input.setAttribute('aria-expanded', 'false');
    input.removeAttribute('aria-activedescendant');
    selection = -1;
  }
  function choose(i, scroll = true) {
    if (!results.length) return;
    if (selection >= 0) matches.children[selection].setAttribute('aria-selected', 'false');
    selection = (i + results.length) % results.length;
    const item = matches.children[selection];
    item.setAttribute('aria-selected', 'true');
    input.setAttribute('aria-activedescendant', item.id);
    if (scroll) item.scrollIntoView({block:'nearest'});
  }
  function openMatches() {
    if (!input.value.trim()) { closeMatches(); return; }
    showCatalog(false);
    results = search(input.value);
    matches.innerHTML = results.length ? results.map((item, index) =>
      '<a id="hit-' + index + '" tabindex="-1" aria-selected="false" role="option" href="#' + esc(item.href) + '">' +
      '<b>' + esc(item.title) + '</b><small>' + esc(item.desc) + '</small><span>' + esc(item.kind) +
      '</span></a>').join('') : '<p>' + tr('Совпадений нет. Попробуйте «таблица», «файл» или Button.Click.', 'No results. Try “grid”, “file” or Button.Click.') + '</p>';
    matches.hidden = false;
    matches.scrollTop = 0;
    input.setAttribute('aria-expanded', 'true');
    selection = -1;
    choose(0, false);
  }
  input.addEventListener('input', openMatches);
  input.addEventListener('focus', openMatches);
  input.addEventListener('keydown', e => {
    if (e.isComposing) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      input.value = '';
      closeMatches();
      input.blur();
    } else if (e.key === 'Tab') {
      closeMatches();
    } else if (!matches.hidden && e.key === 'Enter' && selection >= 0) {
      e.preventDefault();
      matches.children[selection].click();
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (matches.hidden) openMatches();
      else choose(selection + (e.key === 'ArrowDown' ? 1 : -1));
    }
  });
  document.addEventListener('keydown', e => {
    if (e.isComposing || e.altKey) return;
    if (((e.ctrlKey || e.metaKey) && e.code === 'KeyK') ||
      (e.key === '/' && !e.ctrlKey && !e.metaKey && document.activeElement !== input)) {
      e.preventDefault();
      input.focus();
      input.select();
    } else if (e.key === 'Escape') {
      closeMatches();
      showCatalog(false);
    }
  });
  document.addEventListener('click', e => {
    if (!e.target.closest('.lookup')) closeMatches();
    if (!e.target.closest('#catalog, #browse')) showCatalog(false);
    const anchor = e.target.closest('a');
    if (!anchor || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
    if (anchor.classList.contains('skip')) {
      e.preventDefault();
      const element = $(anchor.hash.slice(1));
      element.tabIndex = -1;
      element.focus({preventScroll: true});
      element.scrollIntoView();
      return;
    }
    if (matches.contains(anchor)) {
      input.value = '';
      closeMatches();
    }
    if (anchor.getAttribute('href')?.startsWith('#') && anchor.hash.slice(1) === route()) {
      e.preventDefault();
      goToTarget();
    }
  });
  directories();
  for (const a of nav.querySelectorAll('a[href^="#"]')) navLinks.set(a.hash.slice(1), a);
  window.addEventListener('hashchange', goToTarget);
  window.addEventListener('scroll', scheduleUpdate, {passive: true});
  window.addEventListener('resize', scheduleUpdate);
  if (location.hash) {
    goToTarget();
    // Browsers can restore the old pixel offset after executing deferred
    // scripts on reload. Re-align explicit deep links after that restore.
    window.addEventListener('pageshow', event => {
      if (!event.persisted && location.hash) requestAnimationFrame(goToTarget);
    }, {once: true});
  }
  scheduleUpdate();
})();
