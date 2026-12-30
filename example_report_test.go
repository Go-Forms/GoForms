package goforms_test

import (
	goforms "github.com/Go-Forms/GoForms"
)

// Отмечать выполненные задания
func ExampleProgressBar() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Пять заданий", 380, 120)

	bar := goforms.NewProgressBar()
	bar.SetBounds(16, 16, 340, 32)
	bar.SetRange(0, 5)
	bar.SetStep(1)

	next := goforms.NewButton("Задание выполнено")
	next.SetBounds(16, 60, 200, 36)
	next.Click.Handle(func(any, goforms.MouseEventArgs) {
		bar.PerformStep()
		next.SetEnabled(bar.Value() < bar.Max())
	})
	form.AddControls(bar, next)
	form.SetAcceptButton(next)

	goforms.Run(form)
}

// Загрузить отчёт и выбрать строку
func ExampleListView_batch() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Результаты", 400, 220)

	report := goforms.NewListView([]string{"Участник", "Баллы"})
	report.SetColumnWidth(1, 90)
	report.SetDock(goforms.DockFill)
	form.AddControl(report)
	rows := [][]string{
		{"Анна", "98"},
		{"Пётр", "95"},
		{"Ирина", "91"},
	}
	report.AddRows(rows...)
	report.SelectedIndexChanged.Handle(func(any, goforms.EventArgs) {
		if i := report.SelectedIndex(); i >= 0 {
			form.SetText("Результат — " + report.Rows[i][0])
		}
	})
	report.SetSelectedIndex(0)

	goforms.Run(form)
}

// Включать и отключать подсказки
func ExampleToolTip_lifetime() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Участник", 340, 120)

	help := goforms.NewToolTip()
	name := goforms.NewTextBox()
	name.SetBounds(16, 16, 290, 36)
	visible := goforms.NewCheckBox("Показывать подсказки")
	visible.SetBounds(16, 62, 260, 36)
	visible.CheckedChanged.Handle(func(any, goforms.EventArgs) {
		if visible.Checked() {
			help.SetToolTip(name, "Введите имя участника")
		} else {
			help.RemoveAll()
		}
	})
	form.AddControls(name, visible)
	visible.SetChecked(true)

	goforms.Run(form)
}
