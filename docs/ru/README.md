# GoForms для тех, кто знает WinForms

**[Вся документация и API](https://go-forms.github.io/GoForms/ru/reference.html)** · [Скачать один HTML-файл](https://github.com/Go-Forms/GoForms/releases/download/v0.5.0/GoForms-ru.html)

**[Готовое приложение с таблицей и CSV](../../examples/participants/README.md)** ·
[Замеры скорости](../performance.md) · [Что изменилось после v0.4.0](../architecture.md) ·
[Визуальный редактор](../designer.md)

## Создать проект через VS Code

Установите [GoForms Designer](https://marketplace.visualstudio.com/items?itemName=goforms.goforms-designer). В палитре команд выберите **GoForms: Быстрый старт** или **GoForms: Quick Start**. Укажите папку и имя проекта. Под новой формой нажмите **Добавить поле и кнопку**. Дважды щёлкните кнопку и впишите в тело обработчика `mf.textBox1.SetText("Привет!")`. Сохраните файл, нажмите **Shift+F7**, затем **Запуск**. При нажатии кнопки в работающем окне появится приветствие.

В конструкторе 0.14 нажмите **Alt+1** для поиска элемента, **Alt+2** для свойств, **Alt+3** для событий. Клавиши **Alt+F1** открывают справку по выбранному элементу без интернета.

Для существующего модуля Go выполните `go get github.com/Go-Forms/GoForms@v0.5.0`. При переходе с предыдущей версии проверьте [изменения поведения](../architecture.md).

## Первые пять минут

1. Откройте на диске файл [site/ru/reference.html](../../site/ru/reference.html). Если читаете это на GitHub, сначала скачайте проект целиком. Справка работает без сервера. Нажмите **Ctrl+K** или **/**, введите `Button.Click`, `Rows.AddRange` или «проверка данных» и нажмите **Enter**.
2. Установите Go 1.23 или новее и инструменты сборки для вашей ОС по [инструкции Fyne](https://docs.fyne.io/started/quick/). В Windows проверьте `go version`, `gcc --version` и `go env CGO_ENABLED`. Для сборки обычного окна последняя команда должна вывести `1`. Если на площадке нет интернета, подготовьте зависимости [заранее](#работа-без-интернета).
3. Из корня GoForms запустите `go run ./examples/hello`. Введите имя и нажмите **Enter**. Закройте окно. Команда `go run ./examples/participants` откроет [форму для работы со списком](../../examples/participants/README.md).
4. Создайте задачу в пустой папке. Открывать визуальный редактор для этого необязательно.

```sh
go run ./cmd/goforms new ./work/task1
go run ./work/task1
```

В `work/task1` появятся три файла.

| Файл | Что менять |
|---|---|
| `main.go` | Запуск приложения и выбор главной формы |
| `MainForm-designer.go` | Поля, координаты, привязки и подключение обработчиков в `initializeComponent` |
| `MainForm.go` | Обработчики, проверки и работа с данными |

Команда `go run ./cmd/goforms form DetailsForm ./work/task1` создаст ещё одну пару файлов. Откройте окно из обработчика через `NewDetailsForm().Show()`. Имя типа должно начинаться с заглавной буквы. Генератор оставляет существующие файлы на месте.

**Сохраните решение отдельно.** Папка `work/` исключена из Git этого репозитория и использует его `go.mod`. Для сдачи самостоятельного проекта перенесите свои файлы в отдельный модуль и проверьте сборку именно того комплекта, который будете сдавать.

## Как начать в собственном модуле

Если вы получили `GoForms-starter.zip`, в нём уже есть форма, локальная копия библиотеки и зависимости. Распакуйте его и откройте папку, где лежат `main.go` и `go.mod`. Для проверки выполните `go run .`. Правьте `MainForm-designer.go` и `MainForm.go` в этой папке. Соберите решение командой `go build -o solution.exe .`. Для добавления дочерней формы используйте `go run -C ./GoForms ./cmd/goforms form DetailsForm ..`. При передаче исходников сохраните папки `GoForms` и `vendor`.

Для обычного клона можно подготовить такой модуль вручную. Расположите копию исходников GoForms без папок `.git`, `vendor` и `work` внутри новой папки решения под именем `GoForms`. Из **папки решения** выполните следующие команды с доступом к зависимостям.

```powershell
$env:GOWORK = "off"
Copy-Item -Path ./GoForms/cmd/goforms/template/*.go -Destination .
go mod init example.com/solution
go mod edit "-replace=github.com/Go-Forms/GoForms=./GoForms"
go mod tidy
go mod vendor
go build -o solution.exe .
```

Открывайте файлы в корне решения. Если меняете саму библиотеку в `GoForms`, заново выполните `go mod vendor` с доступом к зависимостям. При обычной сборке Go использует копию из `vendor`.

## Как воспользоваться примером из справки

**Из терминала** можно создать любой пример без копирования. Первая команда ищет по имени и названию, вторая создаёт программу со всеми импортами в пустой папке.

```sh
go run ./cmd/goforms examples таблиц
go run ./cmd/goforms example DataGridView_batch ./work/grid
go run ./work/grid
```

Для полного списка выполните `go run ./cmd/goforms examples`. У каждого примера в справке есть готовая пара команд в разделе «Создать из терминала».

**В браузере** откройте карточку примера и выберите **Программа** для самостоятельного запуска. Скопируйте код в `main.go` в отдельной папке внутри `work/`, например `work/hello`, и выполните `go run ./work/hello`. В папке должен быть один `func main()`. Вкладка **Фрагмент** рассчитана на уже созданную переменную `form`. Вставляйте фрагмент до `goforms.Run(form)`, при необходимости перенесите импорты из полной программы.

Минимальная [форма с проверкой поля](../../example_form_test.go) выглядит так.

```go
package main

import (
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

func main() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Приветствие", 480, 122)

	name := goforms.NewTextBox()
	name.SetBounds(18, 18, 270, 36)
	name.SetPlaceholder("Введите имя")
	hello := goforms.NewButton("Поздороваться")
	hello.SetBounds(302, 18, 160, 36)
	result := goforms.NewLabel("Готово к вводу")
	result.SetBounds(18, 70, 444, 28)
	hello.Click.Handle(func(_ any, _ goforms.MouseEventArgs) {
		text := strings.TrimSpace(name.Text())
		if text == "" {
			result.SetText("Сначала введите имя")
			name.Focus()
			return
		}
		result.SetText("Здравствуйте, " + text + "!")
	})
	form.AddControls(name, hello, result)
	form.SetAcceptButton(hello)
	form.Shown.Handle(func(any, goforms.EventArgs) { name.Focus() })

	goforms.Run(form)
}
```

`NewApplication` вызывайте один раз. Координаты в `SetBounds(x, y, width, height)` задаются относительно родителя в логических единицах. `Show` показывает дополнительную форму. `Run` запускает цикл обработки событий для всего приложения.

## Как оставить форму доступной для визуального редактора

Команды `new` и `form` создают файлы с разметкой в `initializeComponent`. В VS Code откройте файл `*-designer.go` в [GoForms Designer](../designer.md). Чтобы редактор мог прочитать разметку, соблюдайте три правила.

- Координаты и размеры задавайте числами в одном `SetBounds(x, y, width, height)`. Вызов `SetLocation` может остаться незамеченным в редакторе.
- В `SetAnchor` перечисляйте флаги напрямую, например `goforms.AnchorTop | goforms.AnchorRight`. Вспомогательные константы редактор может показать как имена без расшифровки.
- Создавайте таблицу через `goforms.NewDataGridView("Код", "Имя")` и задавайте привязки вызовами `SetColumnDataPropertyName`. Программа с `NewDataGridViewColumns` тоже работает, но редактор этой версии пропускает таблицу.

Все три приёма есть в [разметке формы «Участники»](../../examples/participants/MainForm-designer.go). В [логике формы](../../examples/participants/MainForm.go) можно свободно использовать функции, циклы и структуры.

## Шпаргалка WinForms → GoForms

В примерах `form` — форма, `box` — поле ввода, `grid` — таблица. Индексы начинаются с нуля. Значение `-1` у выбранной строки или элемента означает, что выбора нет.

| В WinForms | В GoForms |
|---|---|
| `Application.Run(form)` | `goforms.Run(form)` |
| `Controls.Add(button)` | `form.AddControl(button)` |
| `Controls.AddRange(...)` | `form.AddControls(label, box, button)` |
| `Controls.Remove(button)` | `form.RemoveControl(button)` |
| `TextBox.Text` | `box.Text()` и `box.SetText("Текст")` |
| `ReadOnly` | `box.SetReadOnly(true)` сохраняет выделение и копирование |
| `Enabled`, `Visible` | `button.SetEnabled(false)`, `button.SetVisible(false)` |
| `DockStyle.Fill` | `grid.SetDock(goforms.DockFill)` |
| `AnchorStyles.Left \| Top \| Right` | `box.SetAnchor(goforms.AnchorLeft \| goforms.AnchorTop \| goforms.AnchorRight)` |
| `Click += handler` | `button.Click.Handle(handler)` |
| `Click -= handler` | `stop := button.Click.Subscribe(handler)`, затем `stop()` |
| `AcceptButton`, `CancelButton` | `form.SetAcceptButton(save)`, `form.SetCancelButton(cancel)` |
| `TabIndex`, `TabStop` | `box.SetTabIndex(1)`, `box.SetTabStop(false)` |
| `KeyPreview` | `form.SetKeyPreview(true)`, затем `form.PreviewKeyDown.Handle(...)` |
| `FormClosing` | `form.Closing.Handle(func(_ any, e *goforms.CancelEventArgs) { e.Cancel = true })` |
| `ShowDialog` в обработчике | `dlg.ShowDialogAsync(func(r goforms.DialogResult) { ... })` |
| `Items.Add` и `Items.AddRange` | `list.AddItem("А")`, `list.AddItems("Б", "В")` |
| `SelectedIndex` | `list.SelectedIndex()`, `list.SetSelectedIndex(i)` |
| `Rows.Add` и `Rows.AddRange` | `grid.AddRow("А", "90")`, `grid.AddRows(rows...)` |
| `Rows[i].Cells[j].Value` | `grid.Cell(i, j)` и `grid.TrySetCell(i, j, "95")` |
| `DataSource` | `grid.SetDataSource(source)` |
| `DataBindings.Add` | `source.Bind(box, "Text", "Name")` |
| `BeginInvoke` | `form.BeginInvoke(func() { ... })` |

В справке раздел **Из WinForms в Go** открывает те же задачи с сигнатурами. Для подсказки в терминале используйте `go doc . DataGridView.AddRows` или `go doc . BindingSource`.

## Частые задачи

### Разместить элементы и сохранить размеры

Для небольшой формы достаточно `SetBounds`. Укажите `AnchorLeft | AnchorRight` вместе с `AnchorTop`, чтобы поле расширялось по горизонтали. Нижнюю панель с `DockBottom` добавляйте перед элементом с `DockFill`. Сначала родитель распределяет место между закреплёнными элементами в порядке добавления. Оставшееся пространство задаёт рамку для `Anchor`.

При создании группы используйте `AddControls`. Для цикла вызовите `panel.SuspendLayout()` и в той же функции `defer panel.ResumeLayout()`. Каждую вложенную приостановку нужно завершить. Заданный в `ResumeLayout(false)` отложенный пересчёт можно запустить через `PerformLayout()`. Подробнее в [примерах компоновки](../../example_layout_test.go) и [справке WinForms по SuspendLayout](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.control.suspendlayout?view=windowsdesktop-9.0).

### Ускорить ввод с клавиатуры

- Вызывайте `box.Focus()` в `Shown`. По **Tab** фокус идёт в порядке `TabIndex` внутри родителя, равные значения сохраняют порядок добавления. `SetTabStop(false)` исключает поле из обхода и не запрещает программный `Focus()`. Порядок обхода может повлиять на перекрывающиеся элементы.
- В однострочном поле **Enter** вызывает доступную кнопку `AcceptButton`. В многострочном вставляет перенос. У кнопки в фокусе приоритет. **Esc** вызывает `CancelButton`. Открытый редактор ячейки первым получает **Esc**.
- `SetKeyPreview(true)` позволяет форме получить событие перед полем. Задайте `e.Handled = true` в `PreviewKeyDown` для клавиши или в `PreviewKeyPress` для символа. Обычные `KeyDown` и `KeyPress` передают копию аргумента. Сочетания, переход по Tab и ввод во вложенных виджетах может обрабатывать драйвер.
- `NewMaskedTextBox("LL-000")` принимает `АБ-123`. Разделитель нужно ввести. Проверяйте `IsMaskCompleted()` и итоговое значение при сохранении. Вставка текста обходит фильтр отдельных символов.

См. [пример для F2](../../example_keys_test.go), [маску и списки](../../example_competition_test.go) и описание [KeyPreview в WinForms](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.form.keypreview?view=windowsdesktop-9.0).

### Заполнить таблицу

Для уже готовых строк передайте весь набор за один вызов. Здесь `rows` имеет тип `[][]string`.

```go
grid := goforms.NewDataGridView("Команда", "Баллы")
grid.SetDock(goforms.DockFill)
grid.SetColumnSizeMode(0, goforms.SizeFill)
grid.SetRowHeight(42)
grid.AddRows(rows...)
form.AddControl(grid)
```

Если формируете строки в цикле, объедините обновления. `defer` ставьте в функции загрузки или обработчике. В `main` он выполнится лишь после выхода из `Run`.

```go
func showRows(grid *goforms.DataGridView, rows [][]string) {
	grid.BeginUpdate()
	defer grid.EndUpdate()
	grid.Clear()
	grid.AddRows(rows...)
}
```

По **F2** или повторному щелчку открывается редактор. **Enter** и **Esc** закрывают его. Значение меняется при вводе, поэтому для отмены всей правки используйте черновик. Обработчик `CellValueChanged` получает изменения пользователя. `SetCell` и `TrySetCell` программно обновляют значение без этого события. Правый щелчок открывает меню для уже выделенной строки.

Для больших наборов выбирайте `SizeFixed` или `SizeFill`. Режим `SizeToContent` измеряет значения. Сравнение режимов и ограничения есть в [замерах](../performance.md). См. [программы для таблицы](../../example_data_test.go) и [описание DataGridView в WinForms](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.datagridview?view=windowsdesktop-9.0).

### Связать таблицу и поля с данными

```go
type Player struct {
	Name  string
	Score int
}
players := []Player{{Name: "Алина", Score: 88}}
source := goforms.NewBindingSource()
source.SetDataSource(&players)
grid := goforms.NewDataGridView("Имя", "Баллы")
grid.SetColumnDataPropertyName(0, "Name")
grid.SetColumnDataPropertyName(1, "Score")
grid.SetDataSource(source)
if err := source.Bind(box, "Text", "Name"); err != nil {
	panic(err)
}
```

Полям структуры нужны заглавные имена. Если заголовки совпадают с именами полей, можно обойтись без `SetColumnDataPropertyName`. Если задали имя хотя бы одному столбцу, явно свяжите остальные столбцы данных. Строку получают по `source.Position()`, запись — по `source.Current()`.

- Передайте `&players` для добавления и удаления записей. Для редактируемой одиночной записи передайте `&player`. Меняйте привязанную коллекцию через `AddNew`, `RemoveCurrent`, `SetField` или обновляйте исходные данные и вызывайте `ResetBindings`.
- `ResetCurrentItem()` обновляет одну текущую запись. Сохраняйте выделение по устойчивому ключу после фильтрации и сортировки. Индекс может указывать уже на другого участника.
- Допустимая правка сразу попадает в модель. При ошибке преобразования обрабатывайте `DataError` и проверяйте `source.EndEdit()` перед сохранением. Для отмены целой карточки работайте с копией записи.
- После поиска или сортировки найдите нужную запись по уникальному коду и передайте её новый индекс в `source.ResetBindingsAt(index)`. Таблица и карточка сразу перейдут на эту запись. Для пустого среза `Position()` вернёт `-1`. [Пример с двумя одинаковыми именами](../../example_filter_test.go) можно создать командой `go run ./cmd/goforms example BindingSource_filter ./work/filter`.
- Пока задан источник, `grid.AddRow`, `grid.AddRows`, `grid.InsertRow`, `grid.RemoveRow`, `grid.Clear` и `SetItems` у привязанных списков пропускаются. Меняйте состав записей через `source.AddNew()`, `source.RemoveAt(i)` или сам срез и `source.ResetBindings()`.
- Подпишитесь на `source.DataError` для ошибок преобразования. В `grid.CellValueChanged` доступно уже записанное значение.
- `source.SetDataSource(nil)` очищает источник. `grid.SetDataSource(nil)` отключает привязку и оставляет видимые данные. `source.Unbind(box, "Text")` снимает отдельную привязку.

#### Какие свойства можно привязать

| Свойство | Элементы | Что попадёт в запись |
|---|---|---|
| `Text` | `TextBox`, `MaskedTextBox` | Текст после успешного преобразования в тип поля |
| `Checked` | `CheckBox`, `RadioButton` | Состояние переключателя |
| `Value` | `NumericUpDown`, `TrackBar`, `ScrollBar` | Число |
| `Value` | `DateTimePicker` | Дата при выборе и при изменении через `SetValue` |
| `SelectionStart` или `Value` | `MonthCalendar` | День, который выбрал пользователь |
| `Text` | `Label`, `LinkLabel`, `RichTextBox` | Только отображение |
| `Value` | `ProgressBar` | Только отображение |

Для полей `float32` и `float64` можно ввести `1,25` или `1.25`. Поле `time.Time` принимает даты `29.02.2028` и `2028-02-29`. Если важно время, используйте RFC 3339, например `2028-02-29T14:30:00+03:00`. Пустая строка сбрасывает дату. При вводе дня без времени сохраняется часовой пояс поля.

Чтобы проверить ввод с клавиатуры и выбор в календаре, откройте [пример с датой](../../example_binding_test.go) или выполните две команды.

```sh
go run ./cmd/goforms example BindingSource_date ./work/date
go run ./work/date
```

См. [примеры привязки](../../example_data_test.go) и [назначение BindingSource в WinForms](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.bindingsource?view=windowsdesktop-9.0).

### Заполнить дерево и открыть меню

```go
tree := goforms.NewTreeView()
root := tree.AddNode(nil, "Проект")
files := tree.AddNodes(root, "main.go", "model.go")
files[0].Tag = 17
tree.SetSelectedNode(files[0])
tree.SetDock(goforms.DockFill)
form.AddControl(tree)
```

`SetSelectedNode` раскрывает путь к узлу. Передайте `nil`, чтобы снять выделение. В обработчике `NodeSelected` проверяйте результат `SelectedNode()` на `nil`. Для большой иерархии добавляйте узлы между `BeginUpdate` и `EndUpdate`, затем выбирайте узел или вызывайте `ExpandAll()`. Меняйте подпись через `SetNodeText` и удаляйте ветку через `RemoveNode`. Не меняйте срезы `Nodes` и `Children` вручную.

| Где нужен правый щелчок | Поведение `SetContextMenu` |
|---|---|
| `ListBox`, `ListView`, подпись узла `TreeView`, поверхность `DataGridView` | Сохраняет текущее выделение. Сначала выберите строку левой кнопкой. |
| Активное поле редактирования в таблице | Открывает меню редактора. |
| `CheckedListBox`, `MonthCalendar`, `TabControl` | Добавьте отдельную кнопку команды. `ContextMenuSupported()` возвращает `false`. |

Есть [две готовые программы](../../example_tree_test.go). Для запуска одной из них выполните следующие команды.

```sh
go run ./cmd/goforms example ContextMenu_lists ./work/menus
go run ./work/menus
```

### Открыть ещё одно окно

```go
open.Click.Handle(func(any, goforms.MouseEventArgs) {
	dialog := NewDetailsForm()
	open.SetEnabled(false)
	dialog.ShowDialogAsync(func(r goforms.DialogResult) {
		open.SetEnabled(true)
		if r == goforms.DialogOK {
			status.SetText("Изменения приняты")
		}
	})
})
```

В дочерней форме вызовите `CloseWithResult(goforms.DialogOK)` для подтверждения. Сгенерированная кнопка «Закрыть» возвращает `DialogCancel`. Для проверки перед выходом задайте `e.Cancel = true` в `Closing`, покажите вопрос и после подтверждения снова вызовите `Close()`, сняв запрет.

До закрытия диалога ввод в других открытых формах GoForms приостановлен. Крестик диалога возвращает `DialogCancel`, если обработчик `Closing` разрешил закрыть окно. `Hide()` временно освобождает родителя, а результат приходит после закрытия. Для независимого окна вызовите `Show()` и подпишитесь на `Closed`. См. [ShowDialog в WinForms](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.form.showdialog?view=windowsdesktop-9.0).

Для простого вопроса используйте `ShowMessageBox`. Блокирующий `ShowDialog()` можно вызывать только из фоновой горутины при работающем цикле интерфейса. См. [примеры форм](../../example_form_test.go) и [готовые диалоги](../../example_dialogs_test.go).

### Прочитать файл без зависания окна

Считайте нужные параметры из полей до запуска горутины. Вычисления и чтение файла выполняйте в ней, обновление окна передайте в `BeginInvoke`. После закрытия формы такой вызов пропускается.

```go
path := pathBox.Text()
go func() {
	data, err := os.ReadFile(path)
	form.BeginInvoke(func() {
		if err != nil {
			status.SetText(err.Error())
			return
		}
		result.SetText(string(data))
	})
}()
```

Для браузера используйте `OpenFileDialog.ReadAll`, как в [загрузке CSV](../../examples/participants/files.go). `Timer.Tick` уже вызывается в потоке интерфейса. Долгую работу из него тоже выносите. См. [правила Fyne для горутин](https://docs.fyne.io/started/goroutines/).

### Сохранить результат

Задайте `file.DefaultFileName` и вызовите `file.Show`. После отмены прежний путь сбрасывается. В обработчике проверьте `ok` и начните запись. Пример для поля `text` и строки состояния `status` находится ниже.

```go
file := goforms.NewSaveFileDialog()
file.DefaultFileName = "result.txt"
file.Show(form, func(path string, ok bool) {
	if !ok {
		return
	}
	file.WriteAllAsync([]byte(text.Text()), func(err error) {
		if err != nil {
			status.SetText(err.Error())
			return
		}
		status.SetText("Файл передан на сохранение — " + path)
	})
})
```

`WriteAllAsync` копирует буфер до возврата из вызова. Обработчик завершения уже работает в потоке интерфейса. На компьютере дождитесь завершения записи перед выходом. В браузерах с [диалогом сохранения](https://developer.mozilla.org/en-US/docs/Web/API/Window/showSaveFilePicker) ошибка записи или закрытия потока придёт в обработчик. При обычном скачивании браузер сам решает, куда помещать файл. Проверьте папку загрузок.

## Быстрый ввод в VS Code

В проекте есть [21 шаблон для Go](../../.vscode/goforms.code-snippets). Откройте **папку GoForms целиком**. В файле `.go` введите `gf` и нажмите **Ctrl+Пробел** или выберите **Snippets → Insert Snippet** в палитре команд. Выберите шаблон и подтвердите вставку. Клавиша **Tab** переходит к следующему полю. Повторённые имена обновляются вместе. Так работают [шаблоны проекта в VS Code](https://code.visualstudio.com/docs/editing/userdefinedsnippets).

| Где вставлять | Сокращения |
|---|---|
| Пустой файл `main.go` | `gfform` создаёт приложение, окно и цикл запуска |
| Функция с переменной `form` | `gftext`, `gflabel`, `gfbutton`, `gfcombo`, `gfpanel`, `gfgrid`, `gflayout` |
| Обработчики | `gfclick` для `button`, `gfchange` для `text`, `gfkey` для формы, `gfselect` для `grid` |
| Рядом с методами формы | `gfhandler` для `func (mf *MainForm) btnSave_Click(...)` |
| Данные | `gfrows` для `grid` и `rows`, `gfbind` для `grid` и `records` |
| Окна и файлы | `gfconfirm`, `gfinput`, `gfopen` и `gfsave`. Последним двум нужно текстовое поле `text` |
| Фоновые задачи | `gftimer` и `gfasync` |

Для короткой программы вставьте `gfform`, оставьте имя `form` и на месте курсора вставьте `gftext`, затем `gfbutton`. В обработчике кнопки напишите `form.SetText(text.Text())`. В методе формы меняйте подставленное имя `form` на имя получателя, например `mf`. Для нового проекта вне репозитория скопируйте только файл шаблонов в папку `.vscode` этого проекта.

## Работа без интернета

Если в комплекте уже есть `vendor/modules.txt`, перейдите сразу к проверке. Для обычного клона один раз выполните с интернетом из корня проекта в PowerShell.

```powershell
$env:GOWORK = "off"
go mod download
go mod verify
go mod vendor
```

Команда [go mod vendor](https://go.dev/ref/mod#go-mod-vendor) пересоздаёт папку `vendor`. Сохраняйте собственные файлы за её пределами. Проверьте комплект в новом окне PowerShell на том компьютере, где будете работать.

```powershell
$env:GOWORK = "off"
$env:GOPROXY = "off"
go test -mod=vendor -tags ci ./...
go build -mod=vendor -o hello.exe ./examples/hello
.\hello.exe
```

Ограничения переменных окружения относятся к текущему окну PowerShell. Первый запуск компилирует графические зависимости и может занять несколько минут. Соберите тестовое приложение заранее, если регламент разрешает подготовку. Проверка без окна с тегом `ci` не заменяет запуск обычной сборки с графическим драйвером. Соблюдайте правила площадки по библиотекам и готовым шаблонам.

### Как быстрее проверять правки

- Перед работой один раз соберите форму в выбранной папке, если регламент разрешает подготовку. На тестовой машине для первой сборки потребовалось больше пяти минут, для повторной после правки — около двух секунд.
- Для проверки формы без GCC выберите в VS Code «GoForms: Запустить в браузере (WebAssembly)». Нужен браузер с WebGL. Проверьте готовую программу и на той платформе, на которой её будут оценивать.
- Если копируете папку вместе с `vendor`, используйте `go build -mod=vendor -trimpath .` с первой сборки во всех копиях на этом компьютере. Go сможет использовать часть кеша после смены папки. [Измерения при переносе проекта](../performance.md#сборка-после-переноса-проекта).
- Запускайте текущую задачу командой `go run .` из её папки. Для проверки логики без открытия окон подойдёт `go test -tags ci .`, если в папке есть тесты.
- Обычная сборка для отладки — `go build -o solution.exe .`. Для компактной копии без отладочных данных выполните `go build -ldflags="-s -w" -o solution.exe .`. [Сравнение времени сборки и размеров](../performance.md#от-изменения-формы-до-готового-exe).

## Если что-то пошло не так

| Симптом | Что проверить |
|---|---|
| Компилятор не знает `AddRows` или `ShowDialogAsync` | Выполните `go env GOMOD` и `go list -m github.com/Go-Forms/GoForms`. Используйте текущий исходный код. У опубликованного тега может быть другой API. |
| Окно не появляется | Для запуска уберите `-tags ci`. Проверьте `gcc --version` и `go env CGO_ENABLED`. |
| После щелчка окно перестало отвечать | Проверьте вызовы `ShowDialog`, чтение файлов и ожидание канала в обработчике. |
| Таблица пустая | Проверьте экспорт полей, `DataPropertyName`, размер контрола и парность `BeginUpdate` с `EndUpdate`. |
| Нужен обработчик списка или дерева | Используйте `SelectedIndexChanged` или `NodeSelected`. Внутренние виджеты могут получать мышь напрямую. Проверьте `ContextMenuSupported()`. |
| Справка открылась без поиска | Открывайте `site/ru/reference.html` вместе с остальными файлами `site/`. При разработке выполните `go generate .`. |
| Запись в папку запрещена Windows | Выберите доступную для записи рабочую папку. Для обычного приложения подойдёт, например, `C:\Dev\GoForms`. |
