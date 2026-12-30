package goforms

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestFlowUpdatesWithoutWindowResize(t *testing.T) {
	test.NewApp()
	p := NewFlowLayoutPanel(400, 100)
	a, b := NewLabel("A"), NewLabel("B")
	a.SetSize(50, 20)
	b.SetSize(50, 20)
	p.AddControls(a, b)
	p.SetSpacing(25)
	assertBounds(t, b, 75, 0, 50, 20)
	p.SetPadding(NewPadding(10))
	assertBounds(t, b, 85, 10, 50, 20)
	a.SetSize(80, 20)
	assertBounds(t, b, 115, 10, 50, 20)
	p.SetFlowDirection(FlowTopDown)
	assertBounds(t, b, 10, 55, 50, 20)
	a.SetVisible(false)
	assertBounds(t, b, 10, 10, 50, 20)
	a.SetVisible(true)
	p.SetWrapContents(false)
	assertBounds(t, b, 10, 55, 50, 20)
}

func TestTableRuntimeStylesSpansAndReuse(t *testing.T) {
	test.NewApp()
	p := NewTableLayoutPanel(400, 100, 2, 2)
	a, b, c := NewLabel("A"), NewLabel("B"), NewLabel("C")
	p.AddControlSpanning(a, 0, 0, 1, 2)
	p.AddControls(b, c)
	p.SetColumnStyle(0, Absolute(80))
	p.SetRowStyle(0, Absolute(30))
	assertBounds(t, a, 0, 0, 80, 100)
	assertBounds(t, b, 80, 0, 320, 30)
	assertBounds(t, c, 80, 30, 320, 70)
	p.RemoveControl(a)
	d := NewLabel("D")
	p.AddControl(d)
	assertBounds(t, d, 0, 0, 80, 30)
}

func TestNestedSuspendLayoutAndReparent(t *testing.T) {
	test.NewApp()
	f := NewForm("Batch", 400, 180)
	defer f.Close()
	p := NewPanel(300, 100)
	top, fill := NewPanel(20, 25), NewPanel(1, 1)
	top.SetDock(DockTop)
	fill.SetDock(DockFill)
	resizes := 0
	fill.Resize.Handle(func(any, EventArgs) { resizes++ })
	p.SuspendLayout()
	p.SuspendLayout()
	p.SetPadding(NewPadding(5))
	p.AddControls(top, fill)
	p.ResumeLayout()
	p.ResumeLayout(false)
	if resizes != 0 {
		t.Fatal("the inner batch performed layout early")
	}
	p.PerformLayout()
	assertBounds(t, fill, 5, 30, 290, 65)
	p.ResumeLayout()
	p.PerformLayout()
	if resizes != 1 {
		t.Fatalf("expected one resize, got %d", resizes)
	}
	top.SetVisible(false)
	assertBounds(t, fill, 5, 5, 290, 90)
	top.SetVisible(true)
	top.SetSize(290, 35)
	assertBounds(t, fill, 5, 40, 290, 55)
	top.SetDock(DockNone)
	assertBounds(t, fill, 5, 5, 290, 90)
	top.SetDock(DockTop)
	f.AddControls(p, top, top)
	if len(f.Controls()) != 2 || len(p.Controls()) != 1 {
		t.Fatal("duplicate ownership after moving a control")
	}
	assertBounds(t, fill, 5, 5, 290, 90)
	fill.AddControl(p)
	if len(fill.Controls()) != 0 {
		t.Fatal("a cycle was accepted")
	}
}

func TestRuntimeAnchorRebasedAtCurrentSize(t *testing.T) {
	test.NewApp()
	p := NewPanel(200, 100)
	b := NewButton("OK")
	b.SetBounds(100, 10, 50, 20)
	b.SetAnchor(AnchorTop | AnchorRight)
	p.AddControl(b)
	p.SetSize(300, 100)
	b.SetLocation(120, 10)
	p.SetSize(350, 100)
	assertBounds(t, b, 170, 10, 50, 20)
}

func BenchmarkPanelAssembly(b *testing.B) {
	test.NewApp()
	for _, n := range []int{20, 100, 500} {
		for _, batch := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/batch=%t", n, batch), func(b *testing.B) {
				controls := make([]Control, n)
				for i := range controls {
					l := NewLabel("Name")
					l.SetBounds(float32(i%10*72), float32(i/10*24), 70, 22)
					controls[i] = l
				}
				p := NewPanel(800, 1200)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if batch {
						p.AddControls(controls...)
					} else {
						for _, c := range controls {
							p.AddControl(c)
						}
					}
					p.SuspendLayout()
					for j := len(controls) - 1; j >= 0; j-- {
						p.RemoveControl(controls[j])
					}
					p.ResumeLayout()
				}
			})
		}
	}
}
