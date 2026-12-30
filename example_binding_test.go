package goforms_test

import (
	"time"

	goforms "github.com/Go-Forms/GoForms"
)

// Ввести дату вручную или выбрать в календаре
func ExampleBindingSource_date() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Дата занятия", 382, 124)

	now := time.Now()
	row := struct{ Day time.Time }{Day: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())}
	source := goforms.NewBindingSource()
	source.SetDataSource(&row)
	box := goforms.NewTextBox()
	box.SetBounds(16, 16, 166, 38)
	picker := goforms.NewDateTimePicker(row.Day)
	picker.SetBounds(196, 16, 166, 38)
	if err := source.Bind(box, "Text", "Day"); err != nil {
		panic(err)
	}
	if err := source.Bind(picker, "Value", "Day"); err != nil {
		panic(err)
	}
	status := goforms.NewLabel("Введите ДД.ММ.ГГГГ или ГГГГ-ММ-ДД")
	status.SetBounds(16, 66, 350, 38)
	source.DataError.Handle(func(any, goforms.BindingErrorEventArgs) {
		status.SetText("Проверьте день, месяц и год")
	})
	source.ItemChanged.Handle(func(any, goforms.BindingItemEventArgs) {
		if row.Day.IsZero() {
			status.SetText("Дата не указана")
			return
		}
		status.SetText("Выбрано " + row.Day.Format("02.01.2006"))
	})
	form.AddControls(box, picker, status)

	goforms.Run(form)
}
