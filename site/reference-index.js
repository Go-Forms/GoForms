// The index also runs from file://. It never needs a server or a network request.
function createReference(api) {
  'use strict';
  const { types, examples } = api;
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
    ['Начало работы', []], ['Текст и ввод', []], ['Списки и таблицы', []],
    ['Контейнеры и расположение', []], ['Диалоги и фоновые задачи', []],
    ['Меню и оформление', []], ['Аргументы событий', []]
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
    ['Application.Run', 'Package.Run', 'Запустить приложение'],
    ['Controls.Add', 'Form.AddControl', 'Добавить элемент на форму'],
    ['Controls.AddRange', 'Form.AddControls', 'Добавить несколько элементов'],
    ['Controls.Remove', 'Form.RemoveControl', 'Убрать элемент с формы'],
    ['Location, Size', 'ControlBase.SetBounds', 'Задать положение и размер'],
    ['AnchorStyles', 'ControlBase.SetAnchor', 'Привязать к краям родителя'],
    ['DockStyle.Fill', 'ControlBase.SetDock', 'Занять свободное место'],
    ['TextBox.Text', 'TextBox.SetText', 'Изменить текст поля'],
    ['Button.Click', 'Button.Click', 'Добавить обработчик нажатия'],
    ['Form.AcceptButton', 'Form.SetAcceptButton', 'Назначить действие по Enter'],
    ['Form.CancelButton', 'Form.SetCancelButton', 'Назначить действие по Esc'],
    ['Form.KeyPreview', 'Form.SetKeyPreview', 'Обработать клавишу сначала на форме'],
    ['Form.FormClosing', 'Form.Closing', 'Отменить закрытие окна'],
    ['Form.ShowDialog', 'Form.ShowDialogAsync', 'Получить результат из другой формы'],
    ['MessageBox.Show', 'Package.ShowMessageBox', 'Подтвердить действие'],
    ['Control.BeginInvoke', 'Form.BeginInvoke', 'Вернуть результат в UI'],
    ['ComboBox.Items.Add', 'ComboBox.AddItem', 'Добавить вариант'],
    ['ComboBox.Items.AddRange', 'ComboBox.AddItems', 'Заполнить список вариантов'],
    ['ListBox.Items.Add', 'ListBox.AddItem', 'Добавить строку в список'],
    ['ListBox.Items.AddRange', 'ListBox.AddItems', 'Добавить сразу несколько строк'],
    ['ListBox.Items.RemoveAt', 'ListBox.RemoveAt', 'Удалить по индексу'],
    ['ListBox.Items.Clear', 'ListBox.Clear', 'Очистить список'],
    ['TreeView.Nodes.Add', 'TreeView.AddNode', 'Добавить один узел'],
    ['TreeView.Nodes.AddRange', 'TreeView.AddNodes', 'Добавить несколько дочерних узлов'],
    ['TreeView.Nodes.Remove', 'TreeView.RemoveNode', 'Удалить ветку с потомками'],
    ['TreeView.Nodes.Clear', 'TreeView.Clear', 'Очистить дерево'],
    ['DataGridView.Rows.Add', 'DataGridView.AddRow', 'Добавить строку'],
    ['DataGridView.Rows.AddRange', 'DataGridView.AddRows', 'Добавить строки пакетом'],
    ['DataGridView.Rows.Clear', 'DataGridView.Clear', 'Очистить таблицу'],
    ['DataGridView.Columns.Add', 'DataGridView.AddColumn', 'Добавить столбец'],
    ['DataGridView.DataSource', 'DataGridView.SetDataSource', 'Привязать строки к модели'],
    ['DataGridView.CurrentCell', 'DataGridView.SelectCell', 'Выбрать ячейку'],
    ['DataBindings.Add', 'BindingSource.Bind', 'Связать поле и запись'],
    ['BindingSource.ResetBindings', 'BindingSource.ResetBindings', 'Перечитать данные модели'],
    ['ListBox.Items', 'ListBox.SetItems', 'Заменить содержимое списка'],
    ['ComboBox.Items', 'ComboBox.SetItems', 'Обновить варианты выбора'],
    ['TabPages.Add', 'TabControl.AddTab', 'Добавить вкладку'],
    ['Timer.Tick', 'Timer.Tick', 'Выполнять действие по таймеру']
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
  const labels = {
    event: 'Событие', field: 'Поле', method: 'Метод', factory: 'Функция',
    function: 'Функция', const: 'Константа', var: 'Переменная'
  };
  for (const name of names) {
    const { about: a } = types[name];
    record(name, name, a.title, name === 'Package' ? 'Пакет' : 'Тип',
      [a.keywords, a.use].join(' '), [a.title], 6);
    for (const m of types[name].members || []) {
      const qualified = name + '.' + m.name;
      record(qualified, qualified, m.desc, labels[m.kind], m.sig, [m.name]);
    }
  }
  for (const id of ids) {
    const ex = examples[id];
    record('recipe/' + id, ex.title, id.split('_')[0], 'Пример', ex.body, [keywords[id] || ''], 2);
  }
  for (const [alias, href, task] of equivalents) {
    record(href, href, task, 'WinForms', '', [alias, alias.replace(/^DataGridView\./, ''), task], 4);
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
    if (['home', 'examples', 'winforms', 'start'].includes(href)) return true;
    if (href.startsWith('recipe/')) return has(examples, href.slice(7));
    const [name, member, ...tail] = href.split('.');
    return has(types, name) && !tail.length && (!member || membersByType[name].has(member));
  }
  return { examplesByType, membersByType, memberExamples, groups, equivalents, search, valid };
}
