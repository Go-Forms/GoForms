package goforms_test

import (
	"fmt"

	goforms "github.com/Go-Forms/GoForms"
)

// Вызвать меню у выбранной строки или узла
func ExampleContextMenu_lists() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Остатки на складе", 650, 244)

	list := goforms.NewListBox("Книга", "Атлас", "Журнал")
	list.SetBounds(14, 14, 170, 170)
	list.SetSelectedIndex(0)
	report := goforms.NewListView([]string{"Товар", "Кол-во"})
	report.SetBounds(196, 14, 210, 170)
	report.AddRows([]string{"Книга", "12"}, []string{"Атлас", "3"})
	report.SetSelectedIndex(0)
	tree := goforms.NewTreeView()
	tree.SetBounds(418, 14, 215, 170)
	root := tree.AddNode(nil, "Склад")
	shelves := tree.AddNodes(root, "Полка 1", "Полка 2")
	tree.SetSelectedNode(shelves[0])
	status := goforms.NewLabel("Сначала выберите строку. Нажмите правую кнопку мыши для меню.")
	status.SetBounds(14, 196, 620, 36)
	menu := func(title string, value func() string) *goforms.ContextMenu {
		item := goforms.NewMenuItem(title).OnClick(func(any, goforms.EventArgs) {
			status.SetText(value())
		})
		return goforms.NewContextMenu(item)
	}
	list.SetContextMenu(menu("Показать товар", list.SelectedItem))
	report.SetContextMenu(menu("Показать остаток", func() string {
		if row := report.SelectedIndex(); row >= 0 {
			return report.Rows[row][0] + " — " + report.Rows[row][1] + " шт."
		}
		return "Выберите товар"
	}))
	tree.SetContextMenu(menu("Показать место", func() string {
		if node := tree.SelectedNode(); node != nil {
			return node.Text
		}
		return "Выберите полку"
	}))
	form.AddControls(list, report, tree, status)

	goforms.Run(form)
}

// Заполнить дерево, выбрать и удалить ветку
func ExampleTreeView_folders() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Задания по группам", 480, 262)

	tree := goforms.NewTreeView()
	tree.SetBounds(14, 14, 230, 230)
	func() {
		tree.BeginUpdate()
		defer tree.EndUpdate()
		for _, title := range []string{"Группа 1", "Группа 2", "Группа 3"} {
			branch := tree.AddNode(nil, title)
			for i, leaf := range tree.AddNodes(branch, "Задание 1", "Задание 2") {
				leaf.Tag = i + 1
			}
		}
	}()
	status := goforms.NewLabel("")
	status.SetBounds(260, 14, 210, 38)
	tree.NodeSelected.Handle(func(any, goforms.EventArgs) {
		node := tree.SelectedNode()
		switch {
		case node == nil:
			status.SetText("Выберите узел")
		case node.Parent() == nil:
			status.SetText(node.Text)
		default:
			status.SetText(fmt.Sprintf("%s, № %v", node.Parent().Text, node.Tag))
		}
	})
	tree.SetSelectedNode(tree.Nodes[0].Children[0])
	expand := goforms.NewButton("Развернуть всё")
	collapse := goforms.NewButton("Свернуть всё")
	remove := goforms.NewButton("Удалить выбранное")
	expand.SetBounds(260, 62, 200, 38)
	collapse.SetBounds(260, 110, 200, 38)
	remove.SetBounds(260, 158, 200, 38)
	expand.Click.Handle(func(any, goforms.MouseEventArgs) { tree.ExpandAll() })
	collapse.Click.Handle(func(any, goforms.MouseEventArgs) { tree.CollapseAll() })
	remove.Click.Handle(func(any, goforms.MouseEventArgs) { tree.RemoveNode(tree.SelectedNode()) })
	form.AddControls(tree, status, expand, collapse, remove)

	goforms.Run(form)
}
