package goforms

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestThemeOverridesAndFallback(t *testing.T) {
	newHostedApp(t, false)
	spec := DarkTheme()
	spec.TextSize, spec.Padding, spec.InputRadius, spec.InputBorderWidth = 18, 5, 7, 2
	spec.Hover, spec.Disabled, spec.Selection, spec.ScrollBar = RGB(1, 2, 3), RGB(4, 5, 6), RGB(7, 8, 9), RGB(10, 11, 12)
	SetTheme(spec)
	defer SetTheme(LightTheme())
	if CurrentTheme().Name != spec.Name {
		t.Fatal("theme did not persist")
	}
	actual := fyne.CurrentApp().Settings().Theme()
	for name, want := range map[fyne.ThemeColorName]Color{
		theme.ColorNameBackground: spec.Background, theme.ColorNameForeground: spec.Foreground,
		theme.ColorNamePrimary: spec.Primary, theme.ColorNameFocus: spec.Primary, theme.ColorNameInputBackground: spec.InputBackground,
		theme.ColorNameButton: spec.ButtonColor, theme.ColorNameHover: spec.Hover,
		theme.ColorNameInputBorder: spec.Border, theme.ColorNameSeparator: spec.Border, theme.ColorNameDisabled: spec.Disabled,
		theme.ColorNamePlaceHolder: spec.Placeholder, theme.ColorNameSelection: spec.Selection, theme.ColorNameScrollBar: spec.ScrollBar,
		theme.ColorNameError: theme.DefaultTheme().Color(theme.ColorNameError, theme.VariantDark),
	} {
		if got := actual.Color(name, theme.VariantLight); got != want {
			t.Errorf("%v color %v, want %v", name, got, want)
		}
	}
	for name, want := range map[fyne.ThemeSizeName]float32{
		theme.SizeNameText: 18, theme.SizeNamePadding: 5, theme.SizeNameInputRadius: 7, theme.SizeNameInputBorder: 2,
		theme.SizeNameScrollBar: theme.DefaultTheme().Size(theme.SizeNameScrollBar),
	} {
		if got := actual.Size(name); got != want {
			t.Errorf("%v size %v", name, got)
		}
	}
	if actual.Font(fyne.TextStyle{Bold: true}) == nil || actual.Icon(theme.IconNameConfirm) == nil {
		t.Fatal("native fallbacks missing")
	}
}

func TestFormClientAreaAndTransparentBackground(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Main", 440, 230)
	defer f.Close()
	if CurrentApplication() != NewApplication("org.goforms.existing") {
		t.Fatal("application singleton replaced")
	}
	f.SetText("Данные")
	f.SetFixedSize(true)
	f.SetFixedSize(false)
	f.SetIcon(theme.InfoIcon())
	f.CenterOnScreen()
	f.SetPadding(NewPadding(9))
	p := NewPanel(40, 40)
	p.SetDock(DockFill)
	f.AddControl(p)
	f.Show()
	fill := RGB(22, 35, 48)
	f.SetBackColor(fill)
	f.SetClientSize(510, 310)
	if f.Text() != "Данные" || f.Padding() != NewPadding(9) || f.ClientSize() != fyne.NewSize(510, 310) || f.bg.FillColor != fill || f.bg.Size() != f.ClientSize() {
		t.Errorf("title=%q client=%v background=%v", f.Text(), f.ClientSize(), f.bg.Size())
	}
	if b := p.Bounds(); b.X != 9 || b.Y != 9 || b.Width != 492 || b.Height != 292 {
		t.Errorf("padded panel %+v", b)
	}
	f.SetBackColor(nil)
	if f.bg.FillColor != color.Transparent || f.body.Objects[0] != f.bg {
		t.Fatal("clear the form background without adding another layer")
	}
	f.SetAutoScroll(true)
	f.SetClientSize(610, 400)
	if !f.AutoScroll() || f.designSize() != fyne.NewSize(610, 400) {
		t.Fatal("scrolling form lost client design")
	}
	f.BeginInvoke(nil)
	calls := 0
	f.BeginInvoke(func() { calls++ })
	f.Close()
	f.BeginInvoke(func() { calls++ })
	if calls != 1 {
		t.Errorf("unexpected dispatch count: %d", calls)
	}
}

func TestScrollableAndLayoutPanelBackingColors(t *testing.T) {
	newHostedApp(t, false)
	s := NewScrollBox(260, 100)
	s.SetSize(250, 110)
	s.SetLocation(14, 24)
	s.SetContentSize(360, 680)
	if width, height := s.ContentSize(); width != 360 || height != 680 {
		t.Fatalf("content %fx%f", width, height)
	}
	s.ScrollToBottom()
	if s.scroll.Offset.Y <= 0 {
		t.Fatal("scroll did not move")
	}
	s.ScrollToTop()
	if s.scroll.Offset.Y != 0 {
		t.Fatal("scroll did not reset")
	}
	flow := NewFlowLayoutPanel(190, 110)
	table := NewTableLayoutPanel(190, 110, 2, 2)
	table.SetLocation(12, 13)
	flow.SetLocation(14, 15)
	flow.SetSpacing(13)
	flow.SetWrapContents(false)
	flow.SetFlowDirection(FlowTopDown)
	if flow.Spacing() != 13 || flow.WrapContents() || flow.FlowDirection() != FlowTopDown {
		t.Fatal("flow options")
	}
	for _, pair := range []struct {
		base *ControlBase
		bg   *canvas.Rectangle
	}{
		{&flow.ControlBase, flow.bg}, {&table.ControlBase, table.bg}, {&s.ControlBase, s.bg},
	} {
		paint := RGB(1, 11, 99)
		pair.base.SetBackColor(paint)
		if pair.bg.FillColor != paint {
			t.Error("wrong panel fill")
		}
		pair.base.SetBackColor(nil)
		if pair.bg.FillColor != color.Transparent {
			t.Error("stale panel background")
		}
	}
}

func TestPictureBoxReplacesItsSourceAndFitMode(t *testing.T) {
	newHostedApp(t, false)
	im := image.NewRGBA(image.Rect(0, 0, 9, 7))
	im.Set(2, 1, color.White)
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "Фото.png")
	if err := os.WriteFile(name, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	p := NewPictureBox(40, 80)
	p.LoadBytes("img.png", buf.Bytes())
	p.LoadFile(name)
	if p.img.Resource != nil || p.img.File != name {
		t.Fatal("previous resource hides the file")
	}
	p.LoadImage(im)
	if p.img.Resource != nil || p.img.File != "" || p.img.Image != im {
		t.Fatal("previous file hides image")
	}
	for mode, target := range map[PictureBoxSizeMode]canvas.ImageFill{SizeModeZoom: canvas.ImageFillContain, SizeModeNormal: canvas.ImageFillOriginal, SizeModeStretchImage: canvas.ImageFillStretch} {
		p.SetSizeMode(mode)
		if p.img.FillMode != target {
			t.Errorf("wrong mode: %d", mode)
		}
	}
}

func TestLinkAndRichTextContent(t *testing.T) {
	newHostedApp(t, false)
	l := NewLinkLabelWithURL("Docs", "https://example.org/help")
	l.SetText("Справка")
	if l.Text() != "Справка" || l.URL().Path != "/help" {
		t.Fatal("link properties")
	}
	if err := l.SetURL("%zz"); err == nil {
		t.Fatal("invalid escape accepted")
	}
	if err := l.SetURL(""); err != nil || l.URL() != nil {
		t.Fatal("stale link when clearing URL")
	}
	if invalid := NewLinkLabelWithURL("", "%zz"); invalid.URL() != nil {
		t.Fatal("malformed URL")
	}
	r := NewRichTextBox("**Шаг 1**")
	r.SetWordWrap(false)
	if r.rich.Wrapping != fyne.TextWrapOff {
		t.Error("wrapping still on")
	}
	r.AppendText("\n\nШаг 2")
	r.SetWordWrap(true)
	r.ScrollToBottom()
	if r.Text() != "**Шаг 1**\n\nШаг 2" || r.rich.Wrapping != fyne.TextWrapWord {
		t.Fatal("rich text not restored")
	}
}

func TestOwnedPopupsFollowInputAvailability(t *testing.T) {
	f := dialogOwner(t)
	p := NewPanel(500, 400)
	initial := time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC)
	date := NewDateTimePicker(initial)
	choice := NewComboBox("A", "B")
	choice.SetBounds(150, 0, 160, 40)
	hover := NewButton("Hint")
	hover.SetBounds(330, 0, 100, 40)
	p.AddControls(date, choice, hover)
	f.AddControl(p)
	var changes int
	date.ValueChanged.Handle(func(any, EventArgs) { changes++ })
	date.SetValue(initial)
	date.SetValue(initial.AddDate(0, 1, 1))
	if date.Value().Month() != time.July || changes != 1 || date.btn.Text != "2026-07-13" {
		t.Fatal("programmatic date change")
	}
	date.togglePopup()
	if !date.DroppedDown() {
		t.Fatal("calendar closed")
	}
	date.togglePopup()
	if date.DroppedDown() {
		t.Fatal("calendar did not toggle")
	}
	tip := NewToolTip()
	tip.SetToolTip(hover, "Подсказка")
	c := f.Window().Canvas()
	for _, tc := range []struct {
		name string
		open func()
	}{
		{"date", date.togglePopup}, {"combo", func() { test.Tap(choice.w) }},
		{"tip", func() { hover.MouseEnter.Fire(hover, EventArgs{}) }},
	} {
		tc.open()
		if c.Overlays().Top() == nil {
			t.Fatalf("%s popup not shown", tc.name)
		}
		p.SetVisible(false)
		if c.Overlays().Top() != nil {
			t.Errorf("%s popup survived hiding its parent", tc.name)
			c.Overlays().Top().Hide()
		}
		p.SetVisible(true)
		tc.open()
		p.SetEnabled(false)
		if c.Overlays().Top() != nil {
			t.Errorf("%s popup survived disabling its parent", tc.name)
			c.Overlays().Top().Hide()
		}
		p.SetEnabled(true)
	}
}
