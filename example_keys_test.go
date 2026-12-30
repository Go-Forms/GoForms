package goforms_test

import (
	goforms "github.com/Go-Forms/GoForms"
)

// Перехватить F2 и фильтровать ввод на форме
func ExampleForm_keyPreview() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Карточка участника", 414, 170)

	code := goforms.NewTextBox()
	code.SetBounds(14, 14, 230, 36)
	code.SetPlaceholder("Только цифры")
	name := goforms.NewTextBox()
	name.SetBounds(14, 66, 230, 36)
	name.SetPlaceholder("Имя участника")
	hint := goforms.NewLabel("F2 — перейти к коду и выделить текст")
	hint.SetBounds(14, 116, 390, 32)
	form.AddControls(code, name, hint)
	form.SetKeyPreview(true)
	form.PreviewKeyDown.Handle(func(_ any, e *goforms.KeyEventArgs) {
		if e.KeyCode == "F2" && code.Focus() {
			code.SelectAll()
			e.Handled = true
		}
	})
	form.PreviewKeyPress.Handle(func(_ any, e *goforms.KeyPressEventArgs) {
		if code.Focused() {
			e.Handled = e.KeyChar < '0' || e.KeyChar > '9'
		}
	})
	// Вставка из буфера не проходит через KeyPress.
	// Перед сохранением проверьте всё значение code.Text().
	form.Shown.Handle(func(any, goforms.EventArgs) { code.Focus() })

	goforms.Run(form)
}
