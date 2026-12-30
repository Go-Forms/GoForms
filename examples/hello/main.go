// Run from the GoForms directory with go run ./examples/hello.
package main

import (
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

func main() {
	goforms.NewApplication("org.goforms.hello")
	form := goforms.NewForm("Приветствие", 460, 126)

	name := goforms.NewTextBox()
	name.SetBounds(16, 16, 250, 38)
	name.SetPlaceholder("Введите имя")
	name.SetAnchor(goforms.AnchorLeft | goforms.AnchorTop | goforms.AnchorRight)
	button := goforms.NewButton("Поздороваться")
	button.SetBounds(280, 16, 164, 38)
	button.SetAnchor(goforms.AnchorRight | goforms.AnchorTop)
	message := goforms.NewLabel("Введите имя и нажмите Enter")
	message.SetBounds(16, 70, 428, 32)
	message.SetAnchor(goforms.AnchorLeft | goforms.AnchorTop | goforms.AnchorRight)

	button.Click.Handle(func(any, goforms.MouseEventArgs) {
		who := strings.TrimSpace(name.Text())
		if who == "" {
			message.SetText("Введите имя")
			name.Focus()
			return
		}
		message.SetText("Здравствуйте, " + who + "!")
	})
	form.AddControls(name, button, message)
	form.SetAcceptButton(button)
	form.Shown.Handle(func(any, goforms.EventArgs) { name.Focus() })
	goforms.Run(form)
}
