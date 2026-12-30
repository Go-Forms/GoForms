package goforms_test

import (
	"fmt"
	"image"
	"image/color"
	"time"

	goforms "github.com/Go-Forms/GoForms"
)

// Добавить команды в главное меню
func ExampleMenuStrip() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Добавить команды в главное меню", 412, 118)

	text := goforms.NewTextBox()
	text.SetBounds(16, 16, 380, 38)
	text.SetPlaceholder("Введите текст и откройте меню")
	clear := goforms.NewMenuItem("Очистить").OnClick(func(any, goforms.EventArgs) {
		text.Clear()
	})
	exit := goforms.NewMenuItem("Выход").OnClick(func(any, goforms.EventArgs) {
		form.Close()
	})
	file := goforms.NewTopMenu("Файл", clear, goforms.NewMenuSeparator(), exit)
	form.SetMainMenu(goforms.NewMenuStrip(file))
	form.AddControl(text)

	goforms.Run(form)
}

// Назначить меню по правой кнопке мыши
func ExampleContextMenu() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Назначить меню по правой кнопке мыши", 322, 100)

	button := goforms.NewButton("Нажмите правой кнопкой")
	button.SetBounds(16, 16, 290, 40)
	reset := goforms.NewMenuItem("Сбросить счётчик")
	count := 0
	button.Click.Handle(func(any, goforms.MouseEventArgs) {
		count++
		button.SetText(fmt.Sprintf("Нажатий — %d", count))
	})
	reset.Click.Handle(func(any, goforms.EventArgs) {
		count = 0
		button.SetText("Счётчик сброшен")
	})
	button.SetContextMenu(goforms.NewContextMenu(reset))
	form.AddControl(button)

	goforms.Run(form)
}

// Связать панель команд со строкой состояния
func ExampleToolStrip() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Связать панель команд со строкой состояния", 480, 280)

	bar := goforms.NewToolStrip()
	bar.SetDock(goforms.DockTop)
	status := goforms.NewStatusStrip(480, 30)
	status.SetDock(goforms.DockBottom)
	info := status.AddPanel("Готово")
	editor := goforms.NewMultilineTextBox()
	editor.SetDock(goforms.DockFill)
	bar.AddButton("Вставить дату", func() {
		editor.AppendText(time.Now().Format("02.01.2006"))
		info.SetText("Дата добавлена")
	})
	bar.AddSeparator()
	bar.AddButton("Очистить", func() {
		editor.Clear()
		info.SetText("Текст удалён")
	})
	form.AddControls(bar, status, editor)

	goforms.Run(form)
}

// Показать подсказку при наведении
func ExampleToolTip() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Показать подсказку при наведении", 340, 120)

	button := goforms.NewButton("Завершить")
	button.SetBounds(16, 16, 160, 38)
	button.Click.Handle(func(any, goforms.MouseEventArgs) { form.Close() })
	help := goforms.NewToolTip()
	help.SetToolTip(button, "Закрыть окно")
	form.AddControl(button)

	goforms.Run(form)
}

// Вывести изображение из памяти
func ExamplePictureBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Вывести изображение из памяти", 360, 180)

	img := image.NewRGBA(image.Rect(0, 0, 240, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 240; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x), G: uint8(2 * y), B: 175, A: 255})
		}
	}
	picture := goforms.NewPictureBox(360, 180)
	picture.SetDock(goforms.DockFill)
	picture.SetSizeMode(goforms.SizeModeZoom)
	picture.LoadImage(img)
	form.AddControl(picture)

	goforms.Run(form)
}

// Загрузить значок один раз и найти его по имени
func ExampleImageList() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Загрузить значок один раз и найти его по имени", 420, 100)

	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
		<circle cx="16" cy="16" r="15" fill="#007859"/></svg>`)
	icons := goforms.NewImageList()
	icons.Add("ready", goforms.NewResource("ready.svg", data))
	icon := icons.Get("ready")
	form.SetIcon(icon)
	picture := goforms.NewPictureBox(48, 48)
	picture.SetLocation(16, 16)
	picture.LoadBytes(icon.Name(), icon.Content())
	form.AddControl(picture)

	goforms.Run(form)
}

// Оформить заголовок
func ExampleStyle() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Оформить заголовок", 422, 100)

	title := goforms.NewLabel("Итоги соревнования")
	title.SetBounds(16, 16, 390, 46)
	title.SetStyle(goforms.Style{
		ForeColor: goforms.RGB(16, 86, 51),
		BackColor: goforms.RGB(220, 247, 231),
		Font:      goforms.NewFont("", 20, true, false),
	})
	form.AddControl(title)

	goforms.Run(form)
}

// Переключать тему приложения
func ExampleTheme() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Переключать тему приложения", 320, 96)

	dark := goforms.NewCheckBox("Тёмная тема")
	dark.SetBounds(16, 16, 240, 36)
	dark.SetChecked(goforms.CurrentTheme().Dark)
	dark.CheckedChanged.Handle(func(any, goforms.EventArgs) {
		if dark.Checked() {
			goforms.SetTheme(goforms.DarkTheme())
		} else {
			goforms.SetTheme(goforms.LightTheme())
		}
	})
	form.AddControl(dark)

	goforms.Run(form)
}
