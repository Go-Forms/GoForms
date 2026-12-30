package goforms_test

import (
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

// Отфильтровать таблицу и сохранить выбор по коду
func ExampleBindingSource_filter() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Поиск участника", 440, 280)

	type player struct {
		ID   int
		Name string
	}
	all := []player{{12, "Наталья"}, {17, "Иван"}, {24, "Анна"}, {31, "Иван"}}
	view := append([]player(nil), all...)
	source := goforms.NewBindingSource()
	source.SetDataSource(&view)

	search := goforms.NewTextBox()
	search.SetPlaceholder("Введите часть имени")
	search.SetBounds(12, 12, 416, 36)
	search.SetAnchor(goforms.AnchorTop | goforms.AnchorLeft | goforms.AnchorRight)
	grid := goforms.NewDataGridView("Код", "Участник")
	grid.SetBounds(12, 58, 416, 210)
	grid.SetAnchor(goforms.AnchorTop | goforms.AnchorBottom | goforms.AnchorLeft | goforms.AnchorRight)
	grid.SetReadOnly(true)
	grid.SetColumnDataPropertyName(0, "ID")
	grid.SetColumnDataPropertyName(1, "Name")
	grid.SetColumnSizeMode(1, goforms.SizeFill)
	grid.SetDataSource(source)

	search.TextChanged.Handle(func(any, goforms.EventArgs) {
		// Сохраните запись до перезаписи среза. Имена могут совпадать.
		current, selected := source.Current().(player)
		query := strings.ToLower(strings.TrimSpace(search.Text()))
		view = view[:0]
		index := 0
		for _, p := range all {
			if !strings.Contains(strings.ToLower(p.Name), query) {
				continue
			}
			if selected && p.ID == current.ID {
				index = len(view)
			}
			view = append(view, p)
		}
		// Нет совпадений — Position() станет равным -1.
		source.ResetBindingsAt(index)
	})
	form.AddControls(search, grid)

	goforms.Run(form)
}
