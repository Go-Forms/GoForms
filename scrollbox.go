package goforms

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// ScrollBox mirrors System.Windows.Forms.Panel with AutoScroll = true: a
// container with a fixed VIEWPORT size that can display a CONTENT area
// larger than the viewport, scrolling it with scrollbars as needed.
//
// Unlike Panel, a ScrollBox's children are positioned relative to the
// scrollable content area, not the viewport and not the screen - exactly
// like WinForms AutoScroll, where a control's Location is unaffected by the
// current scroll position. Use SetContentSize to grow the content area
// beyond the viewport so scrollbars appear.
type ScrollBox struct {
	ContainerControl
	scroll   *container.Scroll
	bg       *canvas.Rectangle
	contentW float32
	contentH float32
}

// NewScrollBox mirrors `new Panel { AutoScroll = true, Size = new
// Size(viewportW, viewportH) }`. The content area starts equal to the
// viewport; call SetContentSize to make it larger so the box scrolls.
func NewScrollBox(viewportW, viewportH float32) *ScrollBox {
	// The content's layout supplies its minimum size to Fyne's scroll
	// renderer. The background simply follows the actual content area.
	bg := canvas.NewRectangle(color.Transparent)
	bg.Resize(fyne.NewSize(viewportW, viewportH))

	inner := container.NewWithoutLayout(bg)
	inner.Resize(fyne.NewSize(viewportW, viewportH))

	scroll := container.NewScroll(inner)
	scroll.Resize(fyne.NewSize(viewportW, viewportH))

	s := &ScrollBox{scroll: scroll, bg: bg, contentW: viewportW, contentH: viewportH}
	s.initBaseInContainer(scroll, inner, viewportW, viewportH)
	s.initChildren(s, inner, func(size fyne.Size) {
		s.noteExternalLayout()
		s.bg.Resize(size)
		s.overlay.Resize(size)
	})
	s.initStyleTarget(s)
	return s
}

// Fyne sizes a scrolling container to the larger of its viewport and
// Content.MinSize(). A child rectangle's minimum is ignored by hostLayout.
func (s *ScrollBox) hostMinSize() fyne.Size {
	return fyne.NewSize(s.contentW, s.contentH)
}

// SetContentSize resizes the scrollable content area, mirroring the effect
// of WinForms AutoScrollMinSize: once content is larger than the viewport,
// scrollbars appear automatically.
func (s *ScrollBox) SetContentSize(w, h float32) {
	s.contentW, s.contentH = max(0, w), max(0, h)
	s.inner.Resize(s.hostMinSize().Max(s.scroll.Size()))
	s.scroll.Refresh()
}

// ContentSize returns the current scrollable content size.
func (s *ScrollBox) ContentSize() (w, h float32) { return s.contentW, s.contentH }

// applyBackColor implements backColorAware, tinting the content area behind
// any child controls. Use Control.SetBackColor to call it.
func (s *ScrollBox) applyBackColor(c Color) {
	if c == nil {
		c = color.Transparent
	}
	s.bg.FillColor = c
	s.bg.Refresh()
}

// ScrollToTop mirrors setting AutoScrollPosition to the origin.
func (s *ScrollBox) ScrollToTop() { s.scroll.ScrollToTop() }

// ScrollToBottom mirrors scrolling AutoScrollPosition to the content's end,
// e.g. after appending a new control that should be immediately visible.
func (s *ScrollBox) ScrollToBottom() { s.scroll.ScrollToBottom() }

// SetBounds shadows ControlBase.SetBounds to keep the scroll viewport (not
// the independently-sized content area) in sync when the ScrollBox itself is
// resized or moved - see Panel.SetBounds for why this override is needed.
func (s *ScrollBox) SetBounds(x, y, w, h float32) {
	s.ControlBase.SetBounds(x, y, w, h)
	s.scroll.Refresh()
	s.overlay.Resize(s.inner.Size())
}

func (s *ScrollBox) SetSize(w, h float32) {
	s.SetBounds(s.Bounds().X, s.Bounds().Y, w, h)
}

func (s *ScrollBox) SetLocation(x, y float32) {
	s.SetBounds(x, y, s.Bounds().Width, s.Bounds().Height)
}
