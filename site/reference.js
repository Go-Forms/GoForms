/* global createReference */
(() => {
  'use strict';

  const $ = id => document.getElementById(id);
  const content = $('content');
  if (!window.GoFormsAPI || typeof createReference !== 'function') {
    content.innerHTML = '<h1>Не удалось открыть справочник</h1><p>Распакуйте всю папку site и откройте ru/reference.html. Из исходников восстановить индекс можно командой <code>go generate .</code> в корне GoForms.</p>';
    return;
  }
  const { types, examples } = window.GoFormsAPI;
  const { examplesByType, membersByType, memberExamples, groups, equivalents, search, valid } = createReference(window.GoFormsAPI);
  const nav = $('catalog');
  const outline = $('outline');
  const input = $('query');
  const matches = $('matches');
  const browse = $('browse');
  const count = Object.keys(examples).length;
  const fullName = name => name === 'Package' ? 'Пакет goforms' : name;
  const esc = s => String(s).replace(/[&<>"']/g, ch =>
    ({'&':'&amp;', '<':'&lt;', '>':'&gt;', '"':'&quot;', "'":'&#39;'})[ch]);
  const link = (href, label = href) => '<a href="#' + esc(href) + '">' + esc(label) + '</a>';
  const links = names => '<div class="jump-list">' + names.map(n => link(n, fullName(n))).join('') + '</div>';
  const note = html => '<div class="note">' + html + '</div>';
  let headings = [];
  let sources = [];

  const theme = $('theme');
  function setTheme(mode) {
    document.documentElement.dataset.theme = mode;
    theme.title = mode === 'dark' ? 'Включить светлую тему' : 'Включить тёмную тему';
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

  function navigation() {
    nav.innerHTML = link('home', 'Обзор') + link('start', 'Первый проект') +
      link('examples', 'Примеры программ · ' + count) + link('winforms', 'Из WinForms в Go') +
      '<hr>' + [...groups].map(([group, names]) =>
        '<details><summary>' + esc(group) + '</summary>' +
        names.map(n => link(n, fullName(n))).join('') + '</details>').join('') +
      '<hr><a href="guide.html">Руководство</a><a href="datagridview.html">Работа с таблицей</a>' +
      '<a href="index.html">О проекте</a>';
  }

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

  function block(code, label = 'Go', body = '') {
    const id = sources.push({code, body}) - 1;
    const tabs = body ? '<button data-mode="code" aria-pressed="true">Программа</button>' +
      '<button data-mode="body" aria-pressed="false">Фрагмент</button>' : '<span>' + esc(label) + '</span>';
    return '<div class="source" data-source="' + id + '"><div class="source-head">' + tabs +
      '<button data-copy type="button">Копировать</button></div><pre tabindex="0"><code>' +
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
      if (!copied) { notice('Код выделен. Нажмите Ctrl+C.'); return; }
      selection.removeAllRanges();
    }
    notice('Код скопирован');
  }
  content.addEventListener('click', event => {
    const button = event.target.closest('.source button');
    if (!button) return;
    const box = button.closest('[data-source]');
    const code = box.querySelector('code');
    if (button.hasAttribute('data-copy')) { copy(code); return; }
    code.innerHTML = highlight(sources[box.dataset.source][button.dataset.mode]);
    box.querySelectorAll('[data-mode]').forEach(b => b.setAttribute('aria-pressed', String(b === button)));
  });

  function section(id, title) {
    headings.push({id, title});
    return '<h2 id="s-' + id + '">' + esc(title) + '</h2>';
  }
  function title(name, description, parent = '') {
    document.title = name === 'Справочник GoForms' ? name : name + ' · Справочник GoForms';
    return '<div class="trail">' + link('home', 'GoForms') + '<span> / </span>' + (parent || 'Справочник') +
      '</div><h1>' + esc(name) + '</h1><p class="lead">' + esc(description) + '</p>';
  }
  function cards(entries) {
    return '<div class="choices">' + entries.map(([href, caption, detail]) =>
      '<a href="#' + esc(href) + '"><b>' + esc(caption) + '</b><small>' + esc(detail) + '</small></a>'
    ).join('') + '</div>';
  }
  function examplesList(ids) {
    return cards(ids.map(id => ['recipe/' + id, examples[id].title, id.split('_')[0]]));
  }
  function sample(id) {
    const {code, body} = examples[id];
    return block(code, 'Go', body) +
      '<p class="subtle">Сохраните программу в <code>main.go</code> или вставьте фрагмент после создания <code>form</code> и до <code>goforms.Run(form)</code>. Импорты есть в полной программе.</p>';
  }
  function amount(value, forms) {
    const index = {one: 0, few: 1, many: 2}[new Intl.PluralRules('ru').select(value)];
    return value + ' ' + forms[index];
  }
  function home() {
    return title('Справочник GoForms',
      'Ищите по задаче, имени в Go или WinForms. В справочнике ' + amount(Object.keys(types).length - 1, ['тип','типа','типов']) +
      ' и ' + amount(count, ['пример','примера','примеров']) + '. Поиск и код доступны без интернета.') +
      cards([
        ['start', 'Создать первую форму', 'Подготовка, запуск и сборка'],
        ['winforms', 'Перейти с WinForms', 'Свойства, методы и события'],
        ['recipe/BindingSource', 'Связать таблицу с данными', 'BindingSource и DataGridView'],
        ['examples', 'Открыть все примеры', 'Готовые программы и фрагменты']
      ]) + section('popular', 'Часто нужны') +
      links(['Form','Button','TextBox','Label','ComboBox','ListBox','DataGridView','BindingSource',
        'Panel','TableLayoutPanel','OpenFileDialog','Timer']) +
      '<p class="subtle"><kbd>/</kbd> или <kbd>Ctrl K</kbd> открывает поиск. Выберите результат стрелками и нажмите <kbd>Enter</kbd>.</p>' +
      section('tasks', 'Как это сделать') +
      examplesList(['Form_dialog','Form_tabOrder','BindingSource_validation','DataGridView_batch','OpenFileDialog','SaveFileDialog','Form_background','Form_closing']) +
      section('first', 'Окно с кнопкой по умолчанию') + sample('Form');
  }

  function start() {
    return title('Первый проект', 'Используйте исходники той же версии, что и справочник. Для работы без интернета заранее подготовьте зависимости и инструменты сборки.') +
      section('prepare', 'Проверить окружение') +
      '<p>Откройте терминал в папке GoForms с файлом <code>go.mod</code>. Нужен Go 1.23 или новее. Для окна на Windows нужен 64-разрядный GCC с MinGW-w64 в PATH. На Linux нужны C-компилятор и заголовки OpenGL и X11. На macOS установите инструменты разработчика Xcode.</p>' +
      block('go version\ngo env CGO_ENABLED\ngo run ./examples/hello', 'Терминал') +
      '<p>Значение <code>CGO_ENABLED</code> для настольного приложения должно быть <code>1</code>. Первый запуск собирает графические зависимости. Закройте окно, чтобы вернуться в терминал.</p>' +
      section('new', 'Создать форму') +
      block('go run ./cmd/goforms new ./work/task1\ngo run ./cmd/goforms form DetailsForm ./work/task1\ngo run ./work/task1', 'Терминал') +
      '<p>Шаблон разделяет запуск, расположение и обработчики. Для одной программы из справочника создайте отдельную пустую папку <code>work/demo</code> внутри GoForms, сохраните там <code>main.go</code> и выполните <code>go run ./work/demo</code>.</p>' +
      section('snippets', 'Быстрый ввод в VS Code') +
      '<p>Откройте папку GoForms целиком. В файле Go наберите <code>gf</code> и нажмите <kbd>Ctrl</kbd> + <kbd>Пробел</kbd>. Выберите шаблон. Переходите между полями клавишей <kbd>Tab</kbd>.</p>' +
      '<p><code>gfform</code> создаёт программу в пустом файле. Внутри функции используйте <code>gfbutton</code>, <code>gftext</code>, <code>gfgrid</code>, <code>gfbind</code>, <code>gfopen</code> и <code>gfsave</code>. Имя формы по умолчанию — <code>form</code>. В методе шаблона замените его на <code>mf</code>.</p>' +
      section('offline', 'Подготовиться к работе без сети') +
      '<p>В исходном репозитории до отключения интернета выполните <code>go mod vendor</code>. Если папка <code>vendor</code> уже входит в комплект, используйте её сразу. На целевом компьютере проверьте сборку и запуск до начала работы.</p>' +
      block('go test -mod=vendor -tags ci ./...\ngo run -mod=vendor ./examples/participants', 'Терминал') +
      note('Режим <code>-tags ci</code> предназначен для тестов без дисплея. Для запуска интерфейса уберите этот флаг. Внешние модули вашего решения нужно подготовить отдельно.') +
      section('parts', 'Собрать приложение') +
      block('go build -o task1.exe ./work/task1', 'Windows') +
      block('go build -o task1 ./work/task1', 'Linux и macOS') +
      section('next', 'Что дальше') + examplesList(['Form','Panel','BindingSource','ShowMessageBox']);
  }

  function winforms() {
    return title('Из WinForms в Go', 'Слева привычное имя в C#, справа ближайшая операция GoForms. Нажмите имя справа, чтобы открыть сигнатуру и пример.') +
      section('syntax', 'Свойства и обработчики') +
      block('button := goforms.NewButton("Принять")\nbutton.SetBounds(16, 16, 160, 38)\nbutton.Click.Handle(func(sender any, e goforms.MouseEventArgs) {\n\tform.SetText(button.Text())\n})\nform.AddControl(button)') +
      '<p>Значение свойства обычно возвращает метод без аргументов. Для записи вызовите метод с префиксом <code>Set</code>. События принимают типизированную функцию. Если нужна отписка, сохраните функцию, которую возвращает ' + link('Event.Subscribe', 'Subscribe') + '.</p>' +
      section('map', 'Соответствия') +
      '<table class="ref-table"><thead><tr><th>WinForms</th><th>GoForms</th></tr></thead><tbody>' +
      equivalents.map(([name, href, desc]) =>
        '<tr><td><code>' + esc(name) + '</code></td><td>' + link(href) + '<br>' + esc(desc) + '</td></tr>').join('') +
      '</tbody></table>' + section('differences', 'Особенности GoForms') +
      '<ul><li>Индексы строк и столбцов начинаются с нуля. В <code>grid.Cell(row, col)</code> сначала укажите строку.</li>' +
      '<li>Внутри обработчика открывайте второе окно через ' + link('Form.ShowDialogAsync', 'ShowDialogAsync') + '. Передайте функцию, которая получит ответ. Для запрета повторных действий отключите соответствующую кнопку до ответа.</li>' +
      '<li>Получив данные в горутине, меняйте элементы через ' + link('Form.BeginInvoke', 'form.BeginInvoke') + '.</li>' +
      '<li>У таблиц, списков и других составных элементов ввод обрабатывают внутренние виджеты. Используйте их собственные события выбора и изменения.</li></ul>';
  }

  function gallery() {
    let html = title('Примеры программ', 'Каждая программа компилируется отдельно. Чтобы перенести только обработчики и элементы на свою форму, выберите «Фрагмент».');
    let i = 0;
    for (const [group, names] of groups) {
      const ids = Object.keys(examples).filter(id => names.includes(id.split('_')[0]) ||
        (group === 'Диалоги и фоновые задачи' && id.startsWith('Show')));
      if (ids.length) html += section('g' + i++, group) + examplesList(ids);
    }
    return html;
  }

  function recipe(id) {
    const name = id.split('_')[0];
    const owner = types[name] ? name : 'Package';
    const used = Object.keys(types).filter(n => n !== owner &&
      (examples[id].body.includes('goforms.New' + n + '(') || examples[id].body.includes('goforms.' + n)));
    const other = examplesByType[owner].filter(key => key !== id);
    return title(examples[id].title, 'Сохраните программу в main.go и выполните в этой папке команду «go run .»', link('examples', 'Примеры программ')) +
      links([owner, ...used].slice(0, 7)) + sample(id) +
      section('launch','Создать из терминала') +
      '<p>Выполните из корня GoForms. Если папка уже занята, укажите другое имя в обеих командах.</p>' +
      block('go run ./cmd/goforms example ' + id + ' ./work/' + id + '\ngo run ./work/' + id, 'Терминал') +
      (other.length ? section('more','Другие примеры') + examplesList(other) : '') +
      '<p>' + link('start','Как создать проект') + '</p>';
  }

  // Distinguish the low-level input events of a leaf widget from a
  // composite's own selection events. They are all present in Go's API.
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
    return '<code id="m-' + esc(m.name) + '">' + start + rest + '</code>';
  }
  function handler(name, m, focus) {
    if (composites.has(name) && m.owner === 'ControlEvents' && inputEvent.test(m.name) &&
        !(name === 'DataGridView' && m.name === 'MouseUp') &&
        !(selectionControls.has(name) && /^(KeyDown|KeyUp|KeyPress|GotFocus|LostFocus)$/.test(m.name))) {
      return '<p>Ввод обрабатывают вложенные виджеты. Проверьте собственные события этого элемента.</p>';
    }
    const variable = variables[name] || name[0].toLowerCase() + name.slice(1);
    const pointer = m.arg.startsWith('*');
    const arg = (pointer ? '*' : '') + 'goforms.' + m.arg.replace(/^\*/, '');
    const code = variable + '.' + m.name + '.Handle(func(sender any, e ' + arg +
      ') {\n\t' + (m.name.startsWith('PreviewKey') ? '// e.Handled = true останавливает событие' :
      pointer ? '// e.Cancel = true отменяет действие' : '// Ваш код') + '\n})';
    return '<details' + (focus || (name === 'Button' && m.name === 'Click') ? ' open' : '') +
      '><summary>Обработчик ' + esc(m.name) + '</summary>' + block(code) + '</details>';
  }
  function apiLine(name, items, focus) {
    const target = items.some(m => m.name === focus);
    const primary = items[0];
    const sorted = target ? items.slice().sort((a,b) => Number(b.name === focus) - Number(a.name === focus)) : items;
    const ids = [...new Set(sorted.flatMap(m => memberExamples(name, m.name)))];
    const sampleLinks = ids.slice(0, target ? 3 : 1)
      .map(id => link('recipe/' + id, examples[id].title));
    const see = sampleLinks.length ? '<p class="member-examples">' +
      (sampleLinks.length === 1 ? 'Пример · ' : 'Примеры · ') + sampleLinks.join(' · ') + '</p>' : '';
    const from = primary.owner === name ? '' :
      '<p class="from">Из ' + link(primary.owner + '.' + primary.name, primary.owner) + '</p>';
    return '<div class="api-line' + (target ? ' spot' : '') + '">' +
      items.map(m => signature(name, m)).join('') +
      items.map(m => '<p>' + esc(m.desc) + '</p>').join('') +
      (primary.kind === 'event' ? handler(name, primary, target) : '') + see + from + '</div>';
  }

  function memberSections(name, focus) {
    const map = membersByType[name];
    const groups = [
      ['factories', 'Создание и функции', []], ['values', 'Константы', []],
      ['fields', 'Поля', []], ['properties','Свойства', []], ['events','События', []],
      ['methods','Методы', []], ['common-props','Общие свойства', []],
      ['common-events','Общие события', []], ['common-methods','Общие методы', []]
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
      html += section(id, label);
      if (id === 'common-events' && composites.has(name)) {
        html += note('У составного элемента события мыши и клавиатуры могут получать его дочерние виджеты. Для ввода используйте события самого элемента, если они доступны.');
      }
      html += '<div class="api-list">' + rows.map(row => apiLine(name, row, focus)).join('') + '</div>';
    }
    return html;
  }

  function objectPage(name, focus) {
    const page = types[name];
    const a = page.about;
    const ids = examplesByType[name];
    const display = fullName(name);
    let html = title(display, a.use, esc(a.group) + '<span>/</span>' + esc(a.title));
    if (name !== 'Package') {
      html += '<p class="subtle"><code>type ' + esc(name) + (page.kind.startsWith('[') ? '' : ' ') + esc(page.kind) + '</code>';
      if (page.bases?.length) html += ' · Включает ' + page.bases.map(n => link(n)).join(', ');
      html += '</p>';
    }
    if (ids.length) {
      html += section('examples','Примеры') + examplesList(ids);
    }
    const details = memberSections(name, focus);
    const jump = headings.filter(h => h.id !== 'examples').map(h =>
      '<a href="#s-' + h.id + '" data-jump="s-' + h.id + '">' + esc(h.title) + '</a>').join('');
    if (jump) {
      const at = html.indexOf('<h2');
      const items = '<div class="jump-list">' + jump + '</div>';
      html = at === -1 ? html + items : html.slice(0, at) + items + html.slice(at);
    }
    html += details;
    if (a.see) html += section('related','См. также') + links(a.see.split(' '));
    if (page.file) html += '<p class="subtle">Исходный файл <code>' + esc(page.file) + '</code></p>';
    return html;
  }

  function route() {
    try { return decodeURIComponent(location.hash.slice(1)) || 'home'; }
    catch { return ''; }
  }
  function render() {
    const path = route();
    const [name, focus] = path.split('.');
    headings = [];
    sources = [];
    closeMatches();
    showCatalog(false);
    let html;
    if (!valid(path)) {
      html = title('Раздел не найден', 'Проверьте ссылку или выберите раздел в меню.') + link('home', 'На главную');
    } else if (path === 'home') html = home();
    else if (path === 'start') html = start();
    else if (path === 'examples') html = gallery();
    else if (path === 'winforms') html = winforms();
    else if (path.startsWith('recipe/')) html = recipe(path.slice(7));
    else html = objectPage(name, focus);

    content.innerHTML = html;
    outline.innerHTML = headings.length ? '<b>На этой странице</b>' + headings.map(h =>
      '<a href="#s-' + h.id + '" data-jump="s-' + h.id + '">' + esc(h.title) + '</a>').join('') : '';
    nav.querySelector('[aria-current]')?.removeAttribute('aria-current');
    const active = [...nav.querySelectorAll('a')].find(a => a.hash === '#' +
      (path.startsWith('recipe/') ? 'examples' : name));
    if (active) {
      active.setAttribute('aria-current','page');
      const group = active.closest('details');
      if (group) group.open = true;
      if (active.offsetTop < nav.scrollTop || active.offsetTop + active.offsetHeight > nav.scrollTop + nav.clientHeight) {
        nav.scrollTop = Math.max(0, active.offsetTop - 140);
      }
    }
    const selected = focus && valid(path) ? $('m-' + focus) : null;
    content.focus({preventScroll: true});
    if (selected) selected.closest('.api-line').scrollIntoView({block:'center'});
    else window.scrollTo(0,0);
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
      '</span></a>').join('') : '<p>Совпадений нет. Попробуйте «таблица», «файл» или Button.Click.</p>';
    matches.hidden = false;
    matches.scrollTop = 0;
    input.setAttribute('aria-expanded', 'true');
    selection = -1;
    choose(0, false);
  }
  input.addEventListener('input', openMatches);
  input.addEventListener('focus', openMatches);
  input.addEventListener('keydown', e => {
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
    if (anchor.classList.contains('skip') || anchor.hasAttribute('data-jump')) {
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
    if (anchor.hash && anchor.hash.slice(1) === route()) {
      e.preventDefault();
      render();
    }
  });
  window.addEventListener('hashchange', render);
  navigation();
  render();
})();
