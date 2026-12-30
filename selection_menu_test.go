package goforms

import (
	"fmt"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestSingleSelectionChangeHasNoPhantomClear(t *testing.T) {
	test.NewApp()
	list, report := NewListBox("A", "B"), NewListView([]string{"ID", "Name"})
	report.AddRows([]string{"1", "A"}, []string{"2", "B"})
	var a, b []int
	list.SelectedIndexChanged.Handle(func(any, EventArgs) { a = append(a, list.SelectedIndex()) })
	report.SelectedIndexChanged.Handle(func(any, EventArgs) { b = append(b, report.SelectedIndex()) })
	for _, i := range []int{0, 1, 1} {
		list.SetSelectedIndex(i)
		report.SetSelectedIndex(i)
	}
	report.w.Select(widget.TableCellID{Row: 1, Col: 1})
	list.Clear()
	report.Clear()
	want := []int{0, 1, -1}
	if !slices.Equal(a, want) || !slices.Equal(b, want) {
		t.Fatalf("transitions for list %v, report %v", a, b)
	}
}

func TestSelectionMenuDisabledAndReusedRows(t *testing.T) {
	newHostedApp(t, false)
	form := NewForm("Menu", 620, 400)
	defer form.Close()
	list := NewListBox("Alpha", "Beta")
	tree := NewTreeView()
	first := tree.AddNode(nil, "Alpha")
	second := tree.AddNode(nil, "Beta")
	report := NewListView([]string{"Text"})
	report.AddRows([]string{"Alpha"}, []string{"Beta"})
	list.SetBounds(18, 18, 180, 120)
	tree.SetBounds(212, 18, 180, 120)
	report.SetBounds(406, 18, 180, 120)
	form.AddControls(list, tree, report)
	form.Show()
	item := list.w.CreateItem()
	list.w.UpdateItem(0, item)
	list.w.UpdateItem(1, item)
	node := tree.w.CreateNode(false)
	tree.w.UpdateNode(first.id, false, node)
	tree.w.UpdateNode(second.id, false, node)
	for _, tc := range []struct {
		owner interface {
			Control
			ContextMenuSupported() bool
			controlBase() *ControlBase
		}
		target   fyne.CanvasObject
		selected func() bool
	}{
		{list, item, func() bool { return list.SelectedItem() == "Beta" }},
		{tree, node, func() bool { return tree.SelectedNode() == second }},
		{report, report.obj, func() bool { return report.SelectedIndex() == 1 }},
	} {
		c := tc.owner
		if !c.ContextMenuSupported() {
			t.Fatalf("%T has no menu support", c)
		}
		if c == report {
			report.SetSelectedIndex(1)
		} else {
			test.Tap(tc.target.(fyne.Tappable))
		}
		if !tc.selected() {
			t.Fatalf("stale item on %T", c)
		}
		clicks := 0
		c.controlBase().MouseUp.Handle(func(sender any, e MouseEventArgs) {
			if sender == c && e.Button == MouseButtonRight {
				clicks++
			}
		})
		c.SetContextMenu(NewContextMenu(NewMenuItem("Open")))
		canvas := form.Window().Canvas()
		secondary := tc.target.(fyne.SecondaryTappable)
		c.SetEnabled(false)
		test.TapSecondary(secondary)
		if clicks != 0 || canvas.Overlays().Top() != nil {
			t.Fatalf("disabled %T opened menu", c)
		}
		c.SetEnabled(true)
		test.TapSecondary(secondary)
		top := canvas.Overlays().Top()
		if clicks != 1 || top == nil || !tc.selected() {
			t.Fatalf("menu or selection for %T", c)
		}
		canvas.Overlays().Remove(top)
		c.SetContextMenu(nil)
		test.TapSecondary(c.controlBase().obj.(fyne.SecondaryTappable))
		if clicks != 2 || canvas.Overlays().Top() != nil {
			t.Fatalf("removed context menu for %T", c)
		}
	}
}

func TestTreeBatchAndSelection(t *testing.T) {
	test.NewApp()
	tree := NewTreeView()
	win := test.NewWindow(tree.Object())
	defer win.Close()
	foreign := NewTreeView().AddNode(nil, "Foreign")
	if tree.AddNode(foreign, "stray") != nil || len(tree.AddNodes(foreign, "stray")) != 0 || tree.SetSelectedNode(foreign) || tree.RemoveNode(foreign) || tree.SetNodeText(foreign, "unknown") {
		t.Fatal("accepted a node from a different tree")
	}
	visits := 0
	children := tree.w.ChildUIDs
	tree.w.ChildUIDs = func(id string) []string { visits++; return children(id) }
	tree.BeginUpdate()
	root := tree.AddNode(nil, "Root")
	files := tree.AddNodes(root, "One", "Two")
	for i := 0; i < 1000; i++ {
		tree.AddNode(files[0], fmt.Sprint(i))
	}
	if visits != 0 || len(files[0].Children) != 1000 || files[0].Parent() != root || root.Parent() != nil {
		t.Fatalf("unexpected work inside batch %d", visits)
	}
	tree.EndUpdate()
	if visits == 0 {
		t.Fatal("outer EndUpdate did not render")
	}
	before := visits
	tree.EndUpdate()
	if visits != before {
		t.Fatal("extra EndUpdate repainted")
	}
	tree.ExpandAll()
	if !tree.Expanded(root) || !tree.Expanded(files[0]) || tree.Expanded(files[1]) {
		t.Fatal("expand all did not open branches")
	}
	tree.CollapseAll()
	if tree.Expanded(root) {
		t.Fatal("collapse all")
	}
	tree.SetExpanded(root, true)
	if !tree.Expanded(root) || tree.Expanded(files[0]) {
		t.Fatal("expanded wrong branch")
	}
	tree.SetExpanded(root, false)
	tree.SetExpanded(foreign, true)
	var changes []*TreeNode
	tree.NodeSelected.Handle(func(any, EventArgs) { changes = append(changes, tree.SelectedNode()) })
	selected := files[0].Children[1]
	selected.Tag = 17
	tree.SetSelectedNode(files[1])
	tree.SetSelectedNode(selected)
	tree.SetSelectedNode(selected)
	if tree.SelectedNode() != selected || !tree.Expanded(files[0]) || !tree.SetNodeText(selected, "B") || selected.Tag != 17 || selected.Text != "B" {
		t.Fatal("selected node was not revealed or renamed")
	}
	if !tree.RemoveNode(files[0]) || len(root.Children) != 1 || files[0].Parent() != nil || tree.SelectedNode() != nil || tree.SetSelectedNode(selected) || tree.RemoveNode(files[0]) {
		t.Fatal("subtree was left in tree")
	}
	if !slices.Equal(changes, []*TreeNode{files[1], selected, nil}) {
		t.Fatalf("selection changed %d times", len(changes))
	}
	tree.SetSelectedNode(files[1])
	tree.Clear()
	if tree.SelectedNode() != nil || len(tree.Nodes) != 0 || len(tree.byID) != 0 || tree.Expanded(root) {
		t.Fatal("clear retained node or selection")
	}
}

func BenchmarkTreeAssembly(b *testing.B) {
	test.NewApp()
	for _, batch := range []bool{false, true} {
		b.Run(fmt.Sprintf("rows100/batch=%t", batch), func(b *testing.B) {
			tree := NewTreeView()
			titles := make([]string, 100)
			for i := range titles {
				titles[i] = fmt.Sprint(i)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if batch {
					tree.AddNodes(nil, titles...)
				} else {
					for _, title := range titles {
						tree.AddNode(nil, title)
					}
				}
				tree.Clear()
			}
		})
	}
}
