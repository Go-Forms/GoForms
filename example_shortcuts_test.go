package goforms_test

import (
	"fmt"
	"strconv"

	goforms "github.com/Go-Forms/GoForms"
)

// Различить нажатие клавиши и ввод символа
func ExampleTextBox_keys() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Различить нажатие клавиши и ввод символа", 412, 110)

	field := goforms.NewTextBox()
	field.SetBounds(16, 16, 380, 36)
	field.SetPlaceholder("Введите букву или нажмите стрелку")
	status := goforms.NewLabel("Ожидание ввода")
	status.SetBounds(16, 62, 380, 30)
	field.KeyDown.Handle(func(_ any, e goforms.KeyEventArgs) {
		status.SetText("Клавиша — " + e.KeyCode)
	})
	field.KeyPress.Handle(func(_ any, e goforms.KeyPressEventArgs) {
		status.SetText(fmt.Sprintf("Символ — %c", e.KeyChar))
	})
	form.AddControls(field, status)
	form.Shown.Handle(func(any, goforms.EventArgs) { field.Focus() })

	goforms.Run(form)
}

// Получить координаты нажатия
func ExampleButton_mouse() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Получить координаты нажатия", 392, 137)

	target := goforms.NewButton("Нажмите в любой точке кнопки")
	target.SetBounds(16, 16, 360, 105)
	target.MouseDown.Handle(func(_ any, e goforms.MouseEventArgs) {
		if e.Button == goforms.MouseButtonLeft {
			target.SetText(fmt.Sprintf("X = %.0f   Y = %.0f", e.X, e.Y))
		}
	})
	form.AddControl(target)

	goforms.Run(form)
}

// Задать переход по Tab и проверить фокус
func ExampleForm_tabOrder() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Задать переход по Tab и проверить фокус", 382, 164)

	first := goforms.NewTextBox()
	first.SetBounds(16, 16, 350, 36)
	first.SetPlaceholder("Имя")
	first.SetTabIndex(0)
	last := goforms.NewTextBox()
	last.SetBounds(16, 64, 350, 36)
	last.SetPlaceholder("Фамилия")
	last.SetTabIndex(1)
	clear := goforms.NewButton("Очистить")
	clear.SetBounds(16, 112, 150, 36)
	clear.SetTabStop(false)
	clear.Click.Handle(func(any, goforms.MouseEventArgs) {
		first.Clear()
		last.Clear()
		first.Focus()
	})
	form.AddControls(last, first, clear)
	form.Shown.Handle(func(any, goforms.EventArgs) { first.Focus() })

	goforms.Run(form)
}

// Закрепить столбец и перейти к строке
func ExampleDataGridView_scroll() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Закрепить столбец и перейти к строке", 432, 255)

	grid := goforms.NewDataGridView("Номер", "Результат", "Статус")
	grid.SetDock(goforms.DockFill)
	grid.SetColumnWidth(0, 100)
	grid.SetColumnWidth(1, 260)
	grid.SetColumnWidth(2, 220)
	grid.SetScrollBars(goforms.ScrollBarsBoth)
	rows := make([][]string, 100)
	for i := range rows {
		rows[i] = []string{strconv.Itoa(i + 1), strconv.Itoa(2 * i), "Проверено"}
	}
	grid.AddRows(rows...)
	grid.SetFrozenColumns(1)
	form.AddControl(grid)
	form.Shown.Handle(func(any, goforms.EventArgs) {
		grid.SelectCell(49, 1)
		grid.ScrollToRow(49)
	})

	goforms.Run(form)
}

// Расположить кнопку рядом с полем
func ExampleControlBase_bounds() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Расположить кнопку рядом с полем", 384, 85)

	name := goforms.NewTextBox()
	name.SetBounds(16, 16, 220, 38)
	name.SetPlaceholder("Имя")
	b := name.Bounds()
	clear := goforms.NewButton("Очистить")
	clear.SetBounds(b.X+b.Width+12, b.Y, 120, b.Height)
	clear.Click.Handle(func(any, goforms.MouseEventArgs) {
		name.Clear()
		name.Focus()
	})
	form.AddControls(name, clear)

	goforms.Run(form)
}
