package goforms_test

import (
	goforms "github.com/Go-Forms/GoForms"
)

// Открыть текстовый файл
func ExampleOpenFileDialog() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Открыть текстовый файл", 452, 242)

	open := goforms.NewButton("Открыть…")
	open.SetBounds(16, 16, 160, 38)
	text := goforms.NewMultilineTextBox()
	text.SetBounds(16, 66, 420, 160)
	open.Click.Handle(func(any, goforms.MouseEventArgs) {
		file := goforms.NewOpenFileDialog()
		file.Filter = goforms.FileDialogFilter{Description: "Текст", Extensions: []string{".txt"}}
		file.Show(form, func(path string, ok bool) {
			if !ok {
				return
			}
			data, err := file.ReadAll()
			if err != nil {
				goforms.ShowMessageBox(form, err.Error(), "Ошибка чтения",
					goforms.MessageBoxOK, goforms.MessageBoxError, nil)
				return
			}
			text.SetText(string(data))
			form.SetText(path)
		})
	})
	form.AddControls(open, text)

	goforms.Run(form)
}

// Сохранить содержимое поля в файл
func ExampleSaveFileDialog() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Сохранить содержимое поля в файл", 452, 244)

	text := goforms.NewMultilineTextBox()
	text.SetBounds(16, 16, 420, 160)
	text.SetPlaceholder("Введите текст")
	save := goforms.NewButton("Сохранить…")
	save.SetBounds(16, 190, 160, 38)
	save.Click.Handle(func(any, goforms.MouseEventArgs) {
		file := goforms.NewSaveFileDialog()
		file.DefaultFileName = "notes.txt"
		file.Show(form, func(path string, ok bool) {
			if !ok {
				return
			}
			save.SetEnabled(false)
			file.WriteAllAsync([]byte(text.Text()), func(err error) {
				save.SetEnabled(true)
				if err != nil {
					goforms.ShowMessageBox(form, err.Error(), "Ошибка записи",
						goforms.MessageBoxOK, goforms.MessageBoxError, nil)
					return
				}
				form.SetText(path)
			})
		})
	})
	form.AddControls(text, save)

	goforms.Run(form)
}

// Выбрать папку на компьютере
func ExampleFolderBrowserDialog() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Выбрать папку на компьютере", 492, 116)

	choose := goforms.NewButton("Выбрать папку…")
	choose.SetBounds(16, 16, 200, 36)
	path := goforms.NewTextBox()
	path.SetReadOnly(true)
	path.SetBounds(16, 64, 460, 36)
	choose.Click.Handle(func(any, goforms.MouseEventArgs) {
		folder := goforms.NewFolderBrowserDialog()
		folder.Show(form, func(selected string, ok bool) {
			if ok {
				path.SetText(selected)
			}
		})
	})
	form.AddControls(choose, path)

	goforms.Run(form)
}

// Выбрать цвет надписи
func ExampleColorDialog() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Выбрать цвет надписи", 340, 118)

	title := goforms.NewLabel("Пример текста")
	title.SetBounds(16, 16, 300, 30)
	choose := goforms.NewButton("Цвет текста…")
	choose.SetBounds(16, 60, 170, 38)
	choose.Click.Handle(func(any, goforms.MouseEventArgs) {
		dialog := goforms.NewColorDialog()
		dialog.Title = "Цвет текста"
		dialog.Message = "Выберите цвет надписи"
		dialog.Show(form, func(c goforms.Color) { title.SetForeColor(c) })
	})
	form.AddControls(title, choose)

	goforms.Run(form)
}

// Сменить фон по выбору пользователя
func ExampleColorPickerButton() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Сменить фон по выбору пользователя", 340, 160)

	button := goforms.NewColorPickerButton("Выбрать фон…", form)
	button.SetDialogTitle("Цвет фона")
	button.SetBounds(16, 16, 180, 38)
	button.ColorChanged.Handle(func(any, goforms.EventArgs) {
		form.SetBackColor(button.SelectedColor)
	})
	form.AddControl(button)

	goforms.Run(form)
}

// Обновлять индикатор по таймеру
func ExampleTimer() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Обновлять индикатор по таймеру", 402, 88)

	bar := goforms.NewProgressBar()
	bar.SetBounds(16, 16, 370, 30)
	bar.SetRange(0, 100)
	timer := goforms.NewTimer(100)
	value := 0
	timer.Tick.Handle(func(any, goforms.EventArgs) {
		value++
		bar.SetValue(value)
		if value >= 100 {
			timer.Stop()
			form.SetText("Готово")
		}
	})
	form.Shown.Handle(func(any, goforms.EventArgs) { timer.Start() })
	form.Closed.Handle(func(any, goforms.EventArgs) { timer.Stop() })
	form.AddControl(bar)

	goforms.Run(form)
}
