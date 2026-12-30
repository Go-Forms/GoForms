package goforms_test

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	goforms "github.com/Go-Forms/GoForms"
)

// Считать нажатия кнопки
func ExampleButton() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Счётчик", 320, 100)

	button := goforms.NewButton("Нажмите")
	button.SetBounds(18, 18, 190, 38)
	count := 0
	button.Click.Handle(func(_ any, e goforms.MouseEventArgs) {
		count++
		button.SetText(fmt.Sprintf("Нажатий — %d", count))
	})
	form.AddControl(button)

	goforms.Run(form)
}

// Разместить заголовок по центру
func ExampleLabel() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Разместить заголовок по центру", 440, 112)

	title := goforms.NewLabel("Результаты конкурса")
	title.SetBounds(16, 20, 408, 44)
	title.SetFont(goforms.NewFont("", 22, true, false))
	title.SetAlignment(goforms.AlignCenter)
	title.SetAnchor(goforms.AnchorTop | goforms.AnchorLeft | goforms.AnchorRight)
	form.AddControl(title)

	goforms.Run(form)
}

// Проверить целое число при вводе
func ExampleTextBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Проверить целое число при вводе", 400, 114)

	score := goforms.NewTextBox()
	score.SetBounds(16, 16, 260, 38)
	score.SetPlaceholder("Баллы от 0 до 100")
	status := goforms.NewLabel("Введите результат")
	status.SetBounds(16, 64, 370, 28)
	score.TextChanged.Handle(func(any, goforms.EventArgs) {
		n, err := strconv.Atoi(strings.TrimSpace(score.Text()))
		if err != nil || n < 0 || n > 100 {
			status.SetText("Нужно целое число от 0 до 100")
			return
		}
		status.SetText(fmt.Sprintf("Принято баллов — %d", n))
	})
	form.AddControls(score, status)

	goforms.Run(form)
}

// Выделить и скопировать многострочный текст
func ExampleTextBox_multiline() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Выделить и скопировать многострочный текст", 420, 205)

	notes := goforms.NewMultilineTextBox()
	notes.SetBounds(16, 16, 388, 120)
	notes.SetText("Итоги тура\n")
	notes.AppendText("Оценки проверены")
	notes.SetReadOnly(true)
	selectAll := goforms.NewButton("Выделить всё")
	selectAll.SetBounds(16, 148, 180, 36)
	selectAll.Click.Handle(func(any, goforms.MouseEventArgs) {
		notes.Focus()
		notes.SelectAll()
	})
	form.AddControls(notes, selectAll)

	goforms.Run(form)
}

// Проверить номер по маске
func ExampleMaskedTextBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Проверить номер по маске", 340, 80)

	code := goforms.NewMaskedTextBox("00-000")
	code.SetBounds(16, 16, 160, 36)
	code.SetPlaceholder("12-345")
	save := goforms.NewButton("Принять")
	save.SetBounds(190, 16, 130, 36)
	save.SetEnabled(false)
	code.TextChanged.Handle(func(any, goforms.EventArgs) {
		save.SetEnabled(code.IsMaskCompleted())
	})
	save.Click.Handle(func(any, goforms.MouseEventArgs) { form.SetText(code.Text()) })
	form.AddControls(code, save)

	goforms.Run(form)
}

// Показать инструкцию с форматированием
func ExampleRichTextBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Инструкция", 440, 200)

	help := goforms.NewRichTextBox("## Перед стартом\n\n- Откройте проект\n- Проверьте сборку")
	help.SetWordWrap(true)
	help.SetDock(goforms.DockFill)
	form.AddControl(help)

	goforms.Run(form)
}

// Разрешить действие после проверки
func ExampleCheckBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Разрешить действие после проверки", 360, 120)

	ready := goforms.NewCheckBox("Данные проверены")
	ready.SetBounds(16, 16, 290, 36)
	send := goforms.NewButton("Подтвердить")
	send.SetBounds(16, 62, 170, 36)
	send.SetEnabled(ready.Checked())
	ready.CheckedChanged.Handle(func(any, goforms.EventArgs) {
		send.SetEnabled(ready.Checked())
	})
	send.Click.Handle(func(any, goforms.MouseEventArgs) { form.SetText("Подтверждено") })
	form.AddControls(ready, send)

	goforms.Run(form)
}

// Выбрать один из двух вариантов
func ExampleRadioButtonGroup() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Формат участия", 320, 116)

	local := goforms.NewRadioButton("На площадке")
	online := goforms.NewRadioButton("Дистанционно")
	local.SetBounds(16, 12, 210, 38)
	online.SetBounds(16, 56, 210, 38)
	group := goforms.NewRadioButtonGroup()
	group.Add(local)
	group.Add(online)
	local.SetChecked(true)
	form.AddControls(local, online)

	goforms.Run(form)
}

// Рассчитать стоимость по количеству
func ExampleNumericUpDown() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Рассчитать стоимость по количеству", 420, 90)

	qty := goforms.NewNumericUpDown(1, 200, 1)
	qty.SetBounds(16, 16, 170, 48)
	qty.SetIncrement(1)
	price := goforms.NewLabel("Итого 150 ₽")
	price.SetBounds(200, 24, 200, 32)
	qty.ValueChanged.Handle(func(any, goforms.EventArgs) {
		price.SetText(fmt.Sprintf("Итого %d ₽", int(qty.Value())*150))
	})
	form.AddControls(qty, price)

	goforms.Run(form)
}

// Перебирать этапы тура
func ExampleDomainUpDown() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Перебирать этапы тура", 320, 96)

	round := goforms.NewDomainUpDown("Отбор", "Полуфинал", "Финал")
	round.SetBounds(16, 16, 230, 48)
	round.SelectedItemChanged.Handle(func(any, goforms.EventArgs) {
		form.SetText(round.SelectedItem())
	})
	form.AddControl(round)

	goforms.Run(form)
}

// Получить выбранную дату
func ExampleDateTimePicker() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Дата старта", 410, 390)

	day := goforms.NewDateTimePicker(time.Now())
	day.SetBounds(16, 16, 190, 38)
	day.ValueChanged.Handle(func(any, goforms.EventArgs) {
		form.SetText(day.Value().Format("02.01.2006"))
	})
	form.AddControl(day)

	goforms.Run(form)
}

// Вывести день из календаря
func ExampleMonthCalendar() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Календарь", 490, 410)

	calendar := goforms.NewMonthCalendar(time.Now())
	calendar.SetDock(goforms.DockFill)
	calendar.DateChanged.Handle(func(any, goforms.EventArgs) {
		form.SetText(calendar.Value().Format("02.01.2006"))
	})
	form.AddControl(calendar)

	goforms.Run(form)
}

// Показать значение ползунка
func ExampleTrackBar() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Громкость", 370, 80)

	level := goforms.NewTrackBar(0, 100)
	level.SetBounds(16, 16, 240, 36)
	percent := goforms.NewLabel("0 %")
	percent.SetBounds(270, 16, 80, 36)
	level.ValueChanged.Handle(func(any, goforms.EventArgs) {
		percent.SetText(fmt.Sprintf("%.0f %%", level.Value()))
	})
	level.SetValue(60)
	form.AddControls(level, percent)

	goforms.Run(form)
}

// Управлять шагом прокрутки
func ExampleScrollBar() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Управлять шагом прокрутки", 350, 100)

	bar := goforms.NewHScrollBar(0, 50)
	bar.SetBounds(20, 20, 300, 30)
	bar.SetSmallChange(5)
	bar.ValueChanged.Handle(func(any, goforms.EventArgs) {
		form.SetText(fmt.Sprintf("Позиция %.0f", bar.Value()))
	})
	form.AddControl(bar)

	goforms.Run(form)
}

// Обработать ссылку без открытия браузера
func ExampleLinkLabel() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Расписание", 380, 150)

	link := goforms.NewLinkLabel("Показать подробности")
	link.SetBounds(16, 16, 250, 36)
	link.LinkClicked.Handle(func(any, goforms.EventArgs) {
		goforms.ShowMessageBox(form, "Срок сдачи — пятница", "Подробности",
			goforms.MessageBoxOK, goforms.MessageBoxInformation, nil)
	})
	form.AddControl(link)

	goforms.Run(form)
}
