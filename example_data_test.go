package goforms_test

import (
	"fmt"
	"strconv"
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

// Заполнить таблицу и прочитать выбранную строку
func ExampleDataGridView() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Участники", 500, 238)

	grid := goforms.NewDataGridView("Код", "Участник", "Баллы")
	grid.SetDock(goforms.DockFill)
	grid.SetColumnHidden(0, true)
	grid.SetColumnSizeMode(1, goforms.SizeFill)
	grid.SetColumnAlign(2, goforms.AlignRight)
	grid.SetReadOnly(true)
	grid.AddRows(
		[]string{"17", "Мария", "96"},
		[]string{"23", "Иван", "84"},
	)
	grid.SelectionChanged.Handle(func(_ any, e goforms.GridCellEventArgs) {
		if e.Row >= 0 {
			form.SetText("Код участника " + grid.CellByName(e.Row, "Код"))
		}
	})
	form.AddControl(grid)

	goforms.Run(form)
}

// Загрузить 10 000 строк одним пакетом
func ExampleDataGridView_batch() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Результаты", 540, 350)

	grid := goforms.NewDataGridView("Номер", "Задание", "Баллы")
	grid.SetDock(goforms.DockFill)
	grid.SetColumnSizeMode(1, goforms.SizeFill)
	grid.SetRowHeight(42)
	form.AddControl(grid)
	form.Load.Handle(func(any, goforms.EventArgs) {
		grid.BeginUpdate()
		defer grid.EndUpdate()
		grid.Clear()
		for i := 1; i <= 10000; i++ {
			grid.AddRow(strconv.Itoa(i), "Задание "+strconv.Itoa(i), strconv.Itoa(i%101))
		}
	})

	goforms.Run(form)
}

// Добавить в строки кнопки и флажки
func ExampleDataGridView_actions() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Задачи", 560, 240)

	grid := goforms.NewDataGridViewColumns([]*goforms.GridColumn{
		{Name: "name", Title: "Задача", SizeMode: goforms.SizeFill},
		{Name: "done", Title: "Готово", Kind: goforms.GridColumnCheckBox},
		{Name: "open", Title: "Действие", Kind: goforms.GridColumnButton, ButtonText: "Открыть", Width: 120},
	})
	grid.SetDock(goforms.DockFill)
	grid.SetRowHeight(42)
	grid.AddRow("Проверить сборку", "false", "")
	grid.AddRow("Открыть справку", "true", "")
	grid.CellButtonClick.Handle(func(_ any, e goforms.GridCellEventArgs) {
		form.SetText(grid.CellByName(e.Row, "name"))
	})
	form.AddControl(grid)

	goforms.Run(form)
}

// Разрешить ввод и защитить первую строку
func ExampleDataGridView_edit() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Команды", 460, 240)

	grid := goforms.NewDataGridView("Участник", "Команда")
	grid.SetAutoSizeColumnsMode(goforms.SizeFill)
	grid.SetDock(goforms.DockFill)
	grid.SetAllowUserToAddRows(true)
	grid.SetAllowUserToDeleteRows(true)
	grid.AddRow("Елена", "Север")
	grid.UserDeletingRow.Handle(func(_ any, e *goforms.GridRowCancelEventArgs) {
		e.Cancel = e.Row == 0
	})
	grid.CellValueChanged.Handle(func(_ any, e goforms.GridCellValueEventArgs) {
		form.SetText(fmt.Sprintf("Строка %d. Новое значение %s", e.Row+1, e.NewValue))
	})
	form.AddControl(grid)

	goforms.Run(form)
}

// Связать таблицу и поле ввода с моделью
func ExampleBindingSource() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Участники", 432, 265)

	type Player struct {
		Name  string
		Score int
	}
	rows := []Player{{"Лена", 85}, {"Андрей", 94}}
	source := goforms.NewBindingSource()
	source.SetDataSource(&rows)
	grid := goforms.NewDataGridView("Участник", "Баллы")
	grid.SetColumnDataPropertyName(0, "Name")
	grid.SetColumnDataPropertyName(1, "Score")
	grid.SetColumnSizeMode(0, goforms.SizeFill)
	grid.SetBounds(16, 16, 400, 180)
	grid.SetDataSource(source)
	name := goforms.NewTextBox()
	name.SetBounds(16, 210, 400, 38)
	if err := source.Bind(name, "Text", "Name"); err != nil {
		panic(err)
	}
	form.AddControls(grid, name)

	goforms.Run(form)
}

// Проверить ошибку привязки перед сохранением
func ExampleBindingSource_validation() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Проверка данных", 400, 124)

	row := struct{ Score int }{Score: 80}
	source := goforms.NewBindingSource()
	source.SetDataSource(&row)
	box := goforms.NewTextBox()
	box.SetBounds(16, 16, 170, 38)
	if err := source.Bind(box, "Text", "Score"); err != nil {
		panic(err)
	}
	save := goforms.NewButton("Принять")
	save.SetBounds(200, 16, 130, 38)
	status := goforms.NewLabel("Измените баллы")
	status.SetBounds(16, 68, 360, 28)
	source.DataError.Handle(func(_ any, e goforms.BindingErrorEventArgs) {
		status.SetText("Введите целое число")
	})
	source.ItemChanged.Handle(func(any, goforms.BindingItemEventArgs) {
		status.SetText("Значение можно принять")
	})
	save.Click.Handle(func(any, goforms.MouseEventArgs) {
		if source.EndEdit() != nil {
			box.Focus()
			box.SelectAll()
			return
		}
		status.SetText(fmt.Sprintf("Принято баллов — %d", row.Score))
	})
	form.AddControls(box, save, status)
	form.SetAcceptButton(save)

	goforms.Run(form)
}

// Добавить или удалить запись модели
func ExampleBindingSource_rows() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Задачи", 412, 244)

	type Task struct{ Title string }
	tasks := []Task{{"Проверить форму"}}
	source := goforms.NewBindingSource()
	source.SetDataSource(&tasks)
	list := goforms.NewListBox()
	list.SetDisplayMember("Title")
	list.SetDataSource(source)
	list.SetBounds(16, 16, 380, 160)
	add := goforms.NewButton("Добавить")
	add.SetBounds(16, 190, 140, 38)
	add.Click.Handle(func(any, goforms.MouseEventArgs) {
		_, err := source.AddNew()
		if err == nil {
			err = source.SetField(source.Position(), "Title", "Новая задача")
		}
		if err != nil {
			form.SetText(err.Error())
		}
	})
	remove := goforms.NewButton("Удалить")
	remove.SetBounds(174, 190, 140, 38)
	remove.Click.Handle(func(any, goforms.MouseEventArgs) {
		if source.Position() >= 0 {
			if err := source.RemoveCurrent(); err != nil {
				form.SetText(err.Error())
			}
		}
	})
	form.AddControls(list, add, remove)

	goforms.Run(form)
}

// Фильтровать список при вводе
func ExampleListBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Города", 320, 270)

	items := []string{"Москва", "Казань", "Томск", "Омск", "Тула"}
	query := goforms.NewTextBox()
	query.SetPlaceholder("Найти город")
	query.SetBounds(16, 16, 288, 36)
	list := goforms.NewListBox(items...)
	list.SetBounds(16, 64, 288, 190)
	query.TextChanged.Handle(func(any, goforms.EventArgs) {
		key := strings.ToLower(strings.TrimSpace(query.Text()))
		var filtered []string
		for _, item := range items {
			if strings.Contains(strings.ToLower(item), key) {
				filtered = append(filtered, item)
			}
		}
		list.SetItems(filtered)
	})
	form.AddControls(query, list)

	goforms.Run(form)
}

// Получить выбранный вариант
func ExampleComboBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Город", 320, 212)

	city := goforms.NewComboBox("Казань", "Пермь", "Томск")
	city.SetBounds(16, 16, 260, 38)
	city.SetPlaceholder("Выберите город")
	city.SelectedIndexChanged.Handle(func(any, goforms.EventArgs) {
		if city.SelectedIndex() >= 0 {
			form.SetText(city.SelectedItem())
		}
	})
	form.AddControl(city)

	goforms.Run(form)
}

// Получить отмеченные элементы
func ExampleCheckedListBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Перед сдачей", 338, 192)

	list := goforms.NewCheckedListBox("Код", "Тесты", "Документация")
	list.SetBounds(16, 16, 300, 160)
	list.ItemCheck.Handle(func(any, goforms.EventArgs) {
		form.SetText(fmt.Sprintf("Отмечено %d из %d", len(list.CheckedItems()), len(list.Items())))
	})
	form.AddControl(list)

	goforms.Run(form)
}

// Показать отчёт со столбцами
func ExampleListView() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Сводка", 430, 230)

	report := goforms.NewListView([]string{"Город", "Участники"})
	report.SetColumnWidth(0, 180)
	report.AddRow("Казань", "24")
	report.AddRow("Тула", "18")
	report.SetDock(goforms.DockFill)
	form.AddControl(report)

	goforms.Run(form)
}

// Построить дерево из двух уровней
func ExampleTreeView() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Структура проекта", 380, 230)

	tree := goforms.NewTreeView()
	root := tree.AddNode(nil, "Проект")
	tree.AddNode(root, "Исходники")
	tree.AddNode(root, "Тесты")
	tree.SetDock(goforms.DockFill)
	tree.NodeSelected.Handle(func(any, goforms.EventArgs) {
		if node := tree.SelectedNode(); node != nil {
			form.SetText(node.Text)
		}
	})
	form.AddControl(tree)

	goforms.Run(form)
}
