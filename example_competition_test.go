package goforms_test

import (
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

// Добавлять и удалять команды в списке
func ExampleListBox_items() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Команды", 480, 202)

	list := goforms.NewListBox("Север", "Юг")
	list.SetBounds(14, 14, 220, 174)
	list.AddItems("Запад", "Восток")
	list.SetSelectedItem("Юг")
	input := goforms.NewTextBox()
	input.SetBounds(248, 14, 212, 36)
	add := goforms.NewButton("Добавить")
	add.SetBounds(248, 62, 212, 38)
	remove := goforms.NewButton("Удалить выбранную")
	remove.SetBounds(248, 110, 212, 38)
	add.Click.Handle(func(any, goforms.MouseEventArgs) {
		name := strings.TrimSpace(input.Text())
		if name == "" {
			input.Focus()
			return
		}
		list.SetSelectedIndex(list.AddItem(name))
		input.Clear()
		input.Focus()
	})
	remove.Click.Handle(func(any, goforms.MouseEventArgs) {
		list.RemoveAt(list.SelectedIndex())
	})
	form.SetAcceptButton(add)
	form.AddControls(list, input, add, remove)

	goforms.Run(form)
}

// Открыть меню для выбранной строки
func ExampleDataGridView_contextMenu() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Выберите строку и нажмите правую кнопку", 400, 240)

	grid := goforms.NewDataGridView("Команда", "Баллы")
	grid.SetDock(goforms.DockFill)
	grid.SetColumnSizeMode(0, goforms.SizeFill)
	grid.AddRows([]string{"Север", "85"}, []string{"Юг", "92"})
	remove := goforms.NewMenuItem("Удалить выбранную строку")
	remove.Click.Handle(func(any, goforms.EventArgs) {
		if row := grid.SelectedRow(); row >= 0 {
			grid.RemoveRow(row)
		}
	})
	grid.MouseUp.Handle(func(_ any, e goforms.MouseEventArgs) {
		if e.Button == goforms.MouseButtonRight {
			remove.SetEnabled(grid.SelectedRow() >= 0)
		}
	})
	grid.SetContextMenu(goforms.NewContextMenu(remove))
	form.AddControl(grid)

	goforms.Run(form)
}

// Проверить код с кириллицей по маске
func ExampleMaskedTextBox_unicode() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Код участника", 430, 118)

	code := goforms.NewMaskedTextBox("LL-000")
	code.SetBounds(16, 16, 200, 36)
	code.SetPlaceholder("АБ-123")
	status := goforms.NewLabel("Введите две буквы, дефис и три цифры")
	status.SetBounds(16, 64, 390, 32)
	code.TextChanged.Handle(func(any, goforms.EventArgs) {
		if code.IsMaskCompleted() {
			status.SetText("Код принят")
		} else {
			status.SetText("Проверьте код. Пример — АБ-123")
		}
	})
	form.AddControls(code, status)

	goforms.Run(form)
}
