// The index also runs from file://. It never needs a server or a network request.
function createReference(api, chapters) {
  'use strict';
  chapters ??= [];
  const { types, examples } = api;
  const en = api.language === 'en';
  const tr = (ru, english) => en ? english : ru;
  const chapterIds = new Set(chapters.map(c => c.href));
  const has = (obj, key) => Object.prototype.hasOwnProperty.call(obj, key);
  const related = {
    Application: 'Form', Package: 'Form ShowMessageBox ShowInputBox Theme',
    BindingErrorEventArgs: 'BindingSource_validation', BindingItemEventArgs: 'BindingSource_validation',
    CancelEventArgs: 'Form_closing', Control: 'Form_layout', ControlEvents: 'Button TextBox_keys',
    ControlBase: 'Form_tabOrder Form_layout', ContainerControl: 'Panel GroupBox',
    DialogResult: 'Form_dialog ShowMessageBox', EventArgs: 'TextBox', EventHandler: 'Event',
    FileDialogFilter: 'OpenFileDialog SaveFileDialog', MessageBoxButtons: 'ShowMessageBox',
    MessageBoxIcon: 'ShowMessageBox', MenuItem: 'MenuStrip ContextMenu', TopMenu: 'MenuStrip',
    MouseEventArgs: 'Button Button_mouse', MouseButton: 'Button_mouse', KeyEventArgs: 'TextBox_keys',
    KeyPressEventArgs: 'TextBox_keys', AnchorStyle: 'Panel Label', DockStyle: 'Panel ToolStrip',
    FlowDirection: 'FlowLayoutPanel', Padding: 'Panel TableLayoutPanel', Rect: 'ControlBase_bounds',
    SizeType: 'TableLayoutPanel', TrackStyle: 'TableLayoutPanel', TabAlignment: 'ViewContainer',
    TabPage: 'TabControl', TreeNode: 'TreeView', ViewPage: 'ViewContainer', GridColumn: 'DataGridView_actions BindingSource',
    GridColumnKind: 'DataGridView_actions', GridCellEventArgs: 'DataGridView_actions',
    GridCellValueEventArgs: 'DataGridView_edit', GridRowCancelEventArgs: 'DataGridView_edit',
    GridRowEventArgs: 'DataGridView_edit', SizeMode: 'DataGridView_actions', ScrollBars: 'DataGridView_scroll',
    TextAlign: 'Label', Color: 'Style ColorDialog', Font: 'Style Label',
    PictureBoxSizeMode: 'PictureBox', ProgressBar: 'Timer', RadioButton: 'RadioButtonGroup',
    Resource: 'ImageList', StatusStrip: 'ToolStrip', StatusStripPanel: 'ToolStrip',
    DataGridView: 'BindingSource', Form: 'ShowMessageBox ShowInputBox', Button: 'Form_tabOrder',
    TextBox: 'BindingSource_validation', BindingSource: 'DataGridView_edit'
  };
  const names = Object.keys(types);
  const ids = Object.keys(examples);
  const examplesByType = {};
  const membersByType = {};
  const groups = new Map([
    [tr('Начало работы', 'Getting started'), []],
    [tr('Текст и ввод', 'Text and input'), []],
    [tr('Списки и таблицы', 'Lists and tables'), []],
    [tr('Контейнеры и расположение', 'Containers and layout'), []],
    [tr('Диалоги и фоновые задачи', 'Dialogs and background tasks'), []],
    [tr('Меню и оформление', 'Menus and appearance'), []],
    [tr('Аргументы событий', 'Event arguments'), []]
  ]);
  // Only embedded fields and methods are promoted. Constructors, package
  // functions and constants are never methods on an embedded receiver.
  function expand(name, map = new Map(), inherited = false) {
    for (const m of types[name].members || []) {
      if (inherited && !['field', 'event', 'method'].includes(m.kind)) continue;
      if (!map.has(m.name)) map.set(m.name, { ...m, owner: name });
    }
    for (const base of types[name].bases || []) expand(base, map, true);
    return map;
  }
  for (const name of names) {
    const group = types[name].about.group;
    if (!groups.has(group)) groups.set(group, []);
    groups.get(group).push(name);
    membersByType[name] = expand(name);
    const main = ids.filter(k => k === name || k.startsWith(name + '_'));
    examplesByType[name] = main.concat(related[name] ? related[name].split(' ') : []);
  }

  // go/types resolved receiver types before publication. Prefer a short
  // example from the member's own page over an incidental use elsewhere.
  function memberExamples(name, member) {
    const ids = api.usage?.[name + '.' + member] || [];
    function priority(id) {
      if (id === name || id === member) return 0;
      if (id.startsWith(name + '_')) return 1;
      if (examplesByType[name]?.includes(id)) return 2;
      return 3;
    }
    return [...ids].sort((a, b) => priority(a) - priority(b) ||
      examples[a].body.length - examples[b].body.length);
  }

  // The left column is a search alias, not a promise of .NET compatibility.
  const equivalents = [
    ['Application.Run', 'Package.Run', tr('Запустить приложение', 'Run the application')],
    ['Controls.Add', 'Form.AddControl', tr('Добавить элемент на форму', 'Add a control to the form')],
    ['Controls.AddRange', 'Form.AddControls', tr('Добавить несколько элементов', 'Add several controls')],
    ['Controls.Remove', 'Form.RemoveControl', tr('Убрать элемент с формы', 'Remove a control')],
    ['Location, Size', 'ControlBase.SetBounds', tr('Задать положение и размер', 'Set position and size')],
    ['AnchorStyles', 'ControlBase.SetAnchor', tr('Привязать к краям родителя', 'Anchor to the edges of a parent')],
    ['DockStyle.Fill', 'ControlBase.SetDock', tr('Занять свободное место', 'Fill the available area')],
    ['TextBox.Text', 'TextBox.SetText', tr('Изменить текст поля', 'Change the input text')],
    ['Button.Click', 'Button.Click', tr('Добавить обработчик нажатия', 'Handle a button click')],
    ['Form.AcceptButton', 'Form.SetAcceptButton', tr('Назначить действие по Enter', 'Assign the Enter action')],
    ['Form.CancelButton', 'Form.SetCancelButton', tr('Назначить действие по Esc', 'Assign the Escape action')],
    ['Form.KeyPreview', 'Form.SetKeyPreview', tr('Обработать клавишу сначала на форме', 'Preview a key on the form')],
    ['Form.FormClosing', 'Form.Closing', tr('Отменить закрытие окна', 'Cancel closing a window')],
    ['Form.ShowDialog', 'Form.ShowDialogAsync', tr('Получить результат из другой формы', 'Get a response from a dialog')],
    ['MessageBox.Show', 'Package.ShowMessageBox', tr('Подтвердить действие', 'Confirm an action')],
    ['Control.BeginInvoke', 'Form.BeginInvoke', tr('Вернуть результат в UI', 'Return a result to the UI')],
    ['ComboBox.Items.Add', 'ComboBox.AddItem', tr('Добавить вариант', 'Add a choice')],
    ['ComboBox.Items.AddRange', 'ComboBox.AddItems', tr('Заполнить список вариантов', 'Add multiple choices')],
    ['ListBox.Items.Add', 'ListBox.AddItem', tr('Добавить строку в список', 'Add an item to a list')],
    ['ListBox.Items.AddRange', 'ListBox.AddItems', tr('Добавить сразу несколько строк', 'Add multiple items to a list')],
    ['ListBox.Items.RemoveAt', 'ListBox.RemoveAt', tr('Удалить по индексу', 'Remove an item by index')],
    ['ListBox.Items.Clear', 'ListBox.Clear', tr('Очистить список', 'Clear the list')],
    ['TreeView.Nodes.Add', 'TreeView.AddNode', tr('Добавить один узел', 'Add a tree node')],
    ['TreeView.Nodes.AddRange', 'TreeView.AddNodes', tr('Добавить несколько дочерних узлов', 'Add several child nodes')],
    ['TreeView.Nodes.Remove', 'TreeView.RemoveNode', tr('Удалить ветку с потомками', 'Remove a branch and its children')],
    ['TreeView.Nodes.Clear', 'TreeView.Clear', tr('Очистить дерево', 'Clear the tree')],
    ['DataGridView.Rows.Add', 'DataGridView.AddRow', tr('Добавить строку', 'Add a row')],
    ['DataGridView.Rows.AddRange', 'DataGridView.AddRows', tr('Добавить строки пакетом', 'Add rows in a batch')],
    ['DataGridView.Rows.Clear', 'DataGridView.Clear', tr('Очистить таблицу', 'Clear the grid')],
    ['DataGridView.Columns.Add', 'DataGridView.AddColumn', tr('Добавить столбец', 'Add a column')],
    ['DataGridView.DataSource', 'DataGridView.SetDataSource', tr('Привязать строки к модели', 'Bind rows to a model')],
    ['DataGridView.CurrentCell', 'DataGridView.SelectCell', tr('Выбрать ячейку', 'Select a cell')],
    ['DataBindings.Add', 'BindingSource.Bind', tr('Связать поле и запись', 'Bind a field to a record')],
    ['BindingSource.ResetBindings', 'BindingSource.ResetBindings', tr('Перечитать данные модели', 'Refresh the view from the model')],
    ['ListBox.Items', 'ListBox.SetItems', tr('Заменить содержимое списка', 'Replace the list contents')],
    ['ComboBox.Items', 'ComboBox.SetItems', tr('Обновить варианты выбора', 'Refresh the options')],
    ['TabPages.Add', 'TabControl.AddTab', tr('Добавить вкладку', 'Add a tab page')],
    ['Timer.Tick', 'Timer.Tick', tr('Выполнять действие по таймеру', 'Run an action on a timer')]
  ];

  const normalized = value => value.toLowerCase().replace(/ё/g, 'е')
    .replace(/system\.windows\.forms\.|goforms\./g, '').replace(/[(){}\[\]<>*]/g, '').trim();
  const records = [];
  function record(href, title, desc, kind, extra = '', aliases = [], weight = 0) {
    const label = normalized(title);
    const keys = [label, ...aliases.map(normalized)];
    const all = normalized([title, ...aliases, desc, extra].join(' '));
    records.push({ href, title, desc, kind, keys, all, weight });
  }
  const keywords = {
    DataGridView_batch: 'быстро ускорить производительность много строк пакетная загрузка 10000',
    DataGridView: 'создать таблицу столбцы данные вывод таблица',
    DataGridView_actions: 'кнопка ячейка флажок в таблице',
    DataGridView_edit: 'запретить удаление ввод изменить ячейку',
    BindingSource: 'привязка модель списка данных таблица структуры',
    BindingSource_validation: 'валидация проверка данных ввод числа ошибка',
    BindingSource_rows: 'добавить удалить запись участника CRUD',
    Form: 'быстрый старт hello world первое приложение привет мир окно ввод',
    Form_keyPreview: 'перехватить клавишу фильтр ввода горячие клавиши событие F2 цифры',
    Form_tabOrder: 'фокус порядок обхода клавиатура переход',
    Form_dialog: 'второе окно открыть форму результат диалог',
    Form_background: 'goroutine поток асинхронно зависает медленно',
    ListBox: 'поиск фильтр список найти',
    OpenFileDialog: 'читать открыть файл загрузить текст',
    SaveFileDialog: 'сохранить файл записать текст'
  };
  const labels = en ? {
    event: 'Event', field: 'Field', method: 'Method', factory: 'Function',
    function: 'Function', const: 'Constant', var: 'Variable'
  } : {
    event: 'Событие', field: 'Поле', method: 'Метод', factory: 'Функция',
    function: 'Функция', const: 'Константа', var: 'Переменная'
  };
  for (const name of names) {
    const { about: a } = types[name];
    record(name, name, a.title, name === 'Package' ? tr('Пакет', 'Package') : tr('Тип', 'Type'),
      [a.keywords, a.use].join(' '), [a.title], 6);
    for (const m of types[name].members || []) {
      const qualified = name + '.' + m.name;
      record(qualified, qualified, m.desc, labels[m.kind], m.sig, [m.name]);
    }
  }
  for (const id of ids) {
    const ex = examples[id];
    record('recipe/' + id, ex.title, id.split('_')[0], tr('Пример', 'Example'), ex.body, [keywords[id] || ''], 2);
  }
  for (const [alias, href, task] of equivalents) {
    record(href, href, task, 'WinForms', '', [alias, alias.replace(/^DataGridView\./, ''), task], 4);
  }
  // Chapter titles participate in the same ranking as Go symbols.
  // Search their text as a fallback, keeping exact member hits first.
  const tasks = {
    start: ['как создать форму', 'первый проект', 'быстрый старт', 'quick start', 'first form', 'hello world'],
    offline: ['без сети', 'офлайн', 'работа без интернета', 'offline', 'vendor', 'trimpath', 'как ускорить сборку', 'первая сборка', 'faster builds', 'first build'],
    install: ['настройка установки', 'поставить библиотеку', 'install GoForms', 'requirements', 'mingw'],
    participants: ['CSV', 'участники соревнования', 'contest participants', 'фильтр CSV'],
    modal: ['открыть вторую форму', 'как открыть вторую форму', 'open a second form', 'modal dialog'],
    'designer-basics': ['установить конструктор', 'дизайнер VS Code', 'visual designer', 'install designer'],
    'designer-commands': ['горячие клавиши', 'keyboard shortcuts', 'hotkeys'],
    'designer-theme': ['тёмная тема', 'тема приложения', 'theme editor'],
    'csharp-map': ['C#', 'перейти с WinForms', 'migrate from WinForms'],
    'ui-thread': ['поток интерфейса', 'UI thread', 'фоновая задача'],
    overview: ['таблицы DataGridView', 'руководство DataGridView', 'grid tutorial']
  };
  for (const {href, title, group, text} of chapters) {
    record(href, title, group, tr('Глава', 'Guide'), text, tasks[href] || [], 3);
  }
  // Score exact matches first. Do not copy every inherited member into
  // the general index; resolve Button.Click and similar queries on demand.
  function search(query, limit = 14) {
    const q = normalized(query);
    if (!q) return [];
    const words = q.split(/\s+/);
    const hits = new Map();
    function consider(item, score) {
      if (!hits.has(item.href) || score > hits.get(item.href).score) hits.set(item.href, { ...item, score });
    }
    const [target, member, ...tail] = q.split(/[.\s]+/);
    const selected = names.find(n => n.toLowerCase() === target);
    if (selected && member && !tail.length) {
      for (const m of membersByType[selected].values()) {
        const key = m.name.toLowerCase();
        if (key.startsWith(member)) {
          const href = selected + '.' + m.name;
          consider({href, title: href, desc: m.desc, kind: labels[m.kind]}, key === member ? 130 : 89);
        }
      }
    }
    for (const item of records) {
      if (!words.every(word => item.all.includes(word))) continue;
      let rank = 10;
      for (const key of item.keys) {
        if (key === q) { rank = 110; break; }
        if (key.startsWith(q)) rank = Math.max(rank, 80);
        else if (key.includes(q)) rank = Math.max(rank, 55);
        else if (words.every(w => key.includes(w))) rank = Math.max(rank, 45);
      }
      if (normalized(item.desc).includes(q)) rank += 4;
      consider(item, rank + item.weight);
    }
    return [...hits.values()].sort((a,b) => b.score - a.score || a.title.length - b.title.length).slice(0, limit);
  }

  function valid(href) {
    if (chapterIds.has(href) || ['home', 'api', 'examples', 'winforms', 'start'].includes(href)) return true;
    if (href.startsWith('recipe/')) return has(examples, href.slice(7));
    const [name, member, ...tail] = href.split('.');
    return has(types, name) && !tail.length && (member === undefined || membersByType[name].has(member));
  }
  return { examplesByType, membersByType, memberExamples, groups, equivalents, search, valid };
}
