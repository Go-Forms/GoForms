package goforms_test

import (
	"fmt"
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

// Окно с кнопкой по умолчанию
func ExampleForm() {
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

// Получить результат второй формы
func ExampleForm_dialog() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Ответ пользователя", 360, 120)

	open := goforms.NewButton("Подтвердить")
	open.SetBounds(16, 16, 170, 38)
	result := goforms.NewLabel("Ожидается выбор")
	result.SetBounds(16, 66, 320, 28)
	open.Click.Handle(func(any, goforms.MouseEventArgs) {
		dialog := goforms.NewForm("Подтверждение", 320, 120)
		yes := goforms.NewButton("Принять")
		no := goforms.NewButton("Отмена")
		yes.SetBounds(20, 38, 130, 38)
		no.SetBounds(170, 38, 130, 38)
		yes.Click.Handle(func(any, goforms.MouseEventArgs) {
			dialog.CloseWithResult(goforms.DialogOK)
		})
		no.Click.Handle(func(any, goforms.MouseEventArgs) {
			dialog.CloseWithResult(goforms.DialogCancel)
		})
		dialog.AddControls(yes, no)
		dialog.SetAcceptButton(yes)
		dialog.SetCancelButton(no)
		dialog.ShowDialogAsync(func(r goforms.DialogResult) {
			if r == goforms.DialogOK {
				result.SetText("Подтверждено")
			} else {
				result.SetText("Отменено")
			}
		})
	})
	form.AddControls(open, result)

	goforms.Run(form)
}

// Спросить перед закрытием
func ExampleForm_closing() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Спросить перед закрытием", 350, 100)

	confirmed := false
	asking := false
	form.Closing.Handle(func(_ any, e *goforms.CancelEventArgs) {
		if confirmed {
			return
		}
		e.Cancel = true
		if asking {
			return
		}
		asking = true
		goforms.ShowMessageBox(form, "Закрыть окно?", "Выход",
			goforms.MessageBoxYesNo, goforms.MessageBoxQuestion,
			func(r goforms.DialogResult) {
				asking = false
				if r == goforms.DialogYes {
					confirmed = true
					form.Close()
				}
			})
	})
	closeButton := goforms.NewButton("Закрыть окно")
	closeButton.SetBounds(16, 16, 160, 38)
	closeButton.Click.Handle(func(any, goforms.MouseEventArgs) { form.Close() })
	form.AddControl(closeButton)

	goforms.Run(form)
}

// Вернуть результат фоновой работы в UI
func ExampleForm_background() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Расчёт суммы", 400, 120)

	start := goforms.NewButton("Вычислить")
	start.SetBounds(16, 16, 150, 36)
	result := goforms.NewLabel("Ожидание")
	result.SetBounds(16, 65, 360, 28)
	start.Click.Handle(func(any, goforms.MouseEventArgs) {
		start.SetEnabled(false)
		result.SetText("Вычисление…")
		go func() {
			var sum int64
			for i := int64(1); i <= 1000000; i++ {
				sum += i
			}
			form.BeginInvoke(func() {
				result.SetText(fmt.Sprintf("Сумма чисел — %d", sum))
				start.SetEnabled(true)
			})
		}()
	})
	form.AddControls(start, result)

	goforms.Run(form)
}

// Подтвердить удаление
func ExampleShowMessageBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Подтвердить удаление", 360, 100)

	remove := goforms.NewButton("Удалить запись")
	remove.SetBounds(16, 16, 190, 38)
	remove.Click.Handle(func(any, goforms.MouseEventArgs) {
		goforms.ShowMessageBox(form, "Удалить запись?", "Удаление",
			goforms.MessageBoxYesNo, goforms.MessageBoxQuestion,
			func(r goforms.DialogResult) {
				if r == goforms.DialogYes {
					remove.SetEnabled(false)
					remove.SetText("Запись удалена")
				}
			})
	})
	form.AddControl(remove)

	goforms.Run(form)
}

// Запросить строку в диалоге
func ExampleShowInputBox() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Запросить строку в диалоге", 360, 100)

	rename := goforms.NewButton("Переименовать окно")
	rename.SetBounds(16, 16, 230, 38)
	rename.Click.Handle(func(any, goforms.MouseEventArgs) {
		goforms.ShowInputBox(form, "Заголовок", "Новое название", func(text string, ok bool) {
			if ok && strings.TrimSpace(text) != "" {
				form.SetText(text)
			}
		})
	})
	form.AddControl(rename)

	goforms.Run(form)
}

// Отписаться после первого нажатия
func ExampleEvent() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Отписаться после первого нажатия", 330, 100)

	button := goforms.NewButton("Активировать")
	button.SetBounds(16, 16, 190, 38)
	var stop func()
	stop = button.Click.Subscribe(func(any, goforms.MouseEventArgs) {
		stop()
		button.SetText("Активировано")
		button.SetEnabled(false)
	})
	form.AddControl(button)

	goforms.Run(form)
}
