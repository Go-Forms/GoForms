package goforms_test

import (
	"fmt"

	goforms "github.com/Go-Forms/GoForms"
)

// Растянуть содержимое по размеру окна
func ExamplePanel() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Растянуть содержимое по размеру окна", 464, 300)

	form.SetPadding(goforms.NewPadding(12))
	top := goforms.NewPanel(440, 46)
	top.SetDock(goforms.DockTop)
	search := goforms.NewTextBox()
	search.SetPlaceholder("Найти участника")
	search.SetBounds(0, 0, 440, 36)
	search.SetAnchor(goforms.AnchorTop | goforms.AnchorLeft | goforms.AnchorRight)
	top.AddControl(search)
	list := goforms.NewListBox("Лена", "Иван", "Мария")
	list.SetDock(goforms.DockFill)
	form.AddControls(top, list)

	goforms.Run(form)
}

// Изменить расположение за один проход
func ExampleForm_layout() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Изменить расположение за один проход", 360, 200)

	form.SuspendLayout()
	form.SetPadding(goforms.NewPadding(16))
	for i := 1; i <= 4; i++ {
		field := goforms.NewTextBox()
		field.SetPlaceholder(fmt.Sprintf("Поле %d", i))
		field.SetSize(220, 40)
		field.SetDock(goforms.DockTop)
		form.AddControl(field)
	}
	form.ResumeLayout()

	goforms.Run(form)
}

// Переносить кнопки на следующую строку
func ExampleFlowLayoutPanel() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Переносить кнопки на следующую строку", 408, 158)

	flow := goforms.NewFlowLayoutPanel(400, 180)
	flow.SetDock(goforms.DockFill)
	flow.SetPadding(goforms.NewPadding(12))
	flow.SetSpacing(8)
	flow.SetWrapContents(true)
	flow.SuspendLayout()
	for _, city := range []string{"Москва", "Пермь", "Омск", "Казань", "Уфа", "Иркутск"} {
		button := goforms.NewButton(city)
		button.SetSize(115, 36)
		button.Click.Handle(func(any, goforms.MouseEventArgs) {
			form.SetText(city)
		})
		flow.AddControl(button)
	}
	flow.ResumeLayout()
	form.AddControl(flow)

	goforms.Run(form)
}

// Собрать форму из двух столбцов
func ExampleTableLayoutPanel() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Собрать форму из двух столбцов", 440, 172)

	form.SetPadding(goforms.NewPadding(16))
	table := goforms.NewTableLayoutPanel(408, 140, 2, 3)
	table.SetDock(goforms.DockFill)
	table.SetColumnStyle(0, goforms.Absolute(96))
	table.SetColumnStyle(1, goforms.Percent(100))
	table.SetRowStyle(0, goforms.Absolute(44))
	table.SetRowStyle(1, goforms.Absolute(44))
	table.SetRowStyle(2, goforms.Percent(100))
	name := goforms.NewTextBox()
	city := goforms.NewTextBox()
	table.AddControlAt(goforms.NewLabel("Имя"), 0, 0)
	table.AddControlAt(name, 1, 0)
	table.AddControlAt(goforms.NewLabel("Город"), 0, 1)
	table.AddControlAt(city, 1, 1)
	result := goforms.NewLabel("Заполните оба поля")
	table.AddControlSpanning(result, 0, 2, 2, 1)
	refresh := func(any, goforms.EventArgs) {
		result.SetText(name.Text() + " · " + city.Text())
	}
	name.TextChanged.Handle(refresh)
	city.TextChanged.Handle(refresh)
	form.AddControl(table)

	goforms.Run(form)
}

// Объединить параметры печати
func ExampleGroupBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Объединить параметры печати", 360, 162)

	group := goforms.NewGroupBox("Печать", 328, 130)
	group.SetLocation(16, 16)
	colorPrint := goforms.NewCheckBox("В цвете")
	colorPrint.SetBounds(12, 12, 280, 30)
	bothSides := goforms.NewCheckBox("С двух сторон")
	bothSides.SetBounds(12, 50, 280, 30)
	group.AddControls(colorPrint, bothSides)
	form.AddControl(group)

	goforms.Run(form)
}

// Показать карточку рядом со списком
func ExampleSplitContainer() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Показать карточку рядом со списком", 540, 240)

	split := goforms.NewSplitContainer(540, 240, true)
	split.SetDock(goforms.DockFill)
	split.SetSplitterDistance(0.35)
	names := goforms.NewListBox("Ева", "Андрей", "Елена")
	names.SetDock(goforms.DockFill)
	detail := goforms.NewLabel("Выберите участника")
	detail.SetBounds(12, 16, 260, 30)
	names.SelectedIndexChanged.Handle(func(any, goforms.EventArgs) {
		detail.SetText("Участник — " + names.SelectedItem())
	})
	split.Panel1().AddControl(names)
	split.Panel2().AddControl(detail)
	form.AddControl(split)

	goforms.Run(form)
}

// Разделить окно на верхнюю и нижнюю части
func ExampleSplitter() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Разделить окно на верхнюю и нижнюю части", 450, 260)

	split := goforms.NewVerticalSplitter(450, 260)
	split.SetDock(goforms.DockFill)
	split.SetSplitterDistance(0.65)
	editor := goforms.NewMultilineTextBox()
	editor.SetDock(goforms.DockFill)
	preview := goforms.NewLabel("")
	preview.SetDock(goforms.DockFill)
	editor.TextChanged.Handle(func(any, goforms.EventArgs) {
		preview.SetText(editor.Text())
	})
	split.Panel1.AddControl(editor)
	split.Panel2.AddControl(preview)
	form.AddControl(split)

	goforms.Run(form)
}

// Переключаться между вкладками
func ExampleTabControl() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Переключаться между вкладками", 440, 230)

	tabs := goforms.NewTabControl(440, 230)
	tabs.SetDock(goforms.DockFill)
	main := tabs.AddTab("Основное")
	other := tabs.AddTab("Заметки")
	name := goforms.NewTextBox()
	name.SetPlaceholder("Фамилия и имя")
	name.SetBounds(12, 16, 310, 38)
	main.AddControl(name)
	notes := goforms.NewMultilineTextBox()
	notes.SetDock(goforms.DockFill)
	other.AddControl(notes)
	form.AddControl(tabs)

	goforms.Run(form)
}

// Сделать мастер из двух шагов
func ExampleViewContainer() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Сделать мастер из двух шагов", 380, 132)

	pages := goforms.NewViewContainer(380, 160)
	pages.SetDock(goforms.DockFill)
	pages.SetTabAlignment(goforms.TabsHidden)
	first := pages.AddPage("Начало")
	finish := pages.AddPage("Готово")
	next := goforms.NewButton("Далее")
	next.SetBounds(16, 16, 140, 38)
	next.Click.Handle(func(any, goforms.MouseEventArgs) { pages.SelectNext() })
	first.AddControl(next)
	back := goforms.NewButton("Назад")
	back.SetBounds(16, 16, 140, 38)
	back.Click.Handle(func(any, goforms.MouseEventArgs) { pages.SelectPrevious() })
	finish.AddControl(back)
	form.AddControl(pages)

	goforms.Run(form)
}

// Разместить длинную анкету с прокруткой
func ExampleScrollBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Разместить длинную анкету с прокруткой", 360, 240)

	box := goforms.NewScrollBox(360, 240)
	box.SetDock(goforms.DockFill)
	box.SetContentSize(320, 24+44*12)
	box.SuspendLayout()
	for i := 0; i < 12; i++ {
		field := goforms.NewTextBox()
		field.SetPlaceholder(fmt.Sprintf("Ответ %d", i+1))
		field.SetBounds(12, 12+float32(i)*44, 290, 36)
		box.AddControl(field)
	}
	box.ResumeLayout()
	form.AddControl(box)

	goforms.Run(form)
}
