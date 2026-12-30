package goforms

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// DialogResult mirrors System.Windows.Forms.DialogResult.
type DialogResult int

const (
	DialogNone DialogResult = iota
	DialogOK
	DialogCancel
	DialogYes
	DialogNo
)

// Form mirrors System.Windows.Forms.Form: a top level window that owns a
// surface of absolutely-positioned controls, plus the Load/Closing/Closed/
// Resize lifecycle events WinForms developers expect.
//
// Project convention: a form named "MainForm" is split across two files just
// like a WinForms partial class - MainForm.go holds hand-written event
// handlers and logic, MainForm-designer.go holds the generated-looking
// layout: field declarations and a single setupComponents method that calls
// NewForm/NewButton/... and wires bounds + event handlers.
type Form struct {
	app    *Application
	window fyne.Window
	body   *fyne.Container
	bg     *canvas.Rectangle
	childControls
	result                     DialogResult
	padding                    Padding
	loaded                     bool
	shown                      bool
	hidden                     bool
	closing, closed            bool
	modal                      bool
	blockedBy                  *Form
	blocker                    *modalShade
	keyPreview                 bool
	acceptButton, cancelButton *Button

	// design is the client size the form was built for - the one its
	// anchors are measured against, and the one a window too small for it
	// scrolls to reach. Set by NewForm and SetClientSize.
	design fyne.Size
	// autoScroll mirrors Form.AutoScroll; scroll is the container that
	// implements it while it is on.
	autoScroll bool
	scroll     *container.Scroll
	// hasMainMenu records SetMainMenu, which on a phone costs the form the
	// top-left corner of its client area. See menuInset.
	hasMainMenu bool

	Load Event[EventArgs]
	// Shown mirrors Form.Shown: raised once, after Load, the first time the
	// form is put on screen.
	Shown    Event[EventArgs]
	Closing  Event[*CancelEventArgs] // *CancelEventArgs: Cancel must be visible back to the caller, unlike other events
	Closed   Event[EventArgs]
	Resize   Event[EventArgs]
	KeyDown  Event[KeyEventArgs]
	KeyPress Event[KeyPressEventArgs]
	// Preview events use pointers so Handled is visible before dispatch.
	PreviewKeyDown  Event[*KeyEventArgs]
	PreviewKeyPress Event[*KeyPressEventArgs]
}

// NewForm creates a top level form, mirroring `new Form { Text = title,
// ClientSize = new Size(width, height) }`.
func NewForm(title string, width, height float32) *Form {
	app := CurrentApplication()
	w := app.newWindow(title)

	// No background rectangle by default: the window already paints the
	// active theme's background beneath its content, which keeps it in sync
	// with theme foreground colors (e.g. Label text). A rectangle is only
	// added lazily by SetBackColor, when the developer wants an explicit,
	// theme-independent color - forcing one unconditionally here caused
	// low-contrast text under a dark system theme (light label text drawn
	// over a hardcoded white background).
	f := &Form{app: app, window: w, design: fyne.NewSize(width, height)}

	// A custom layout is the only hook Fyne offers for "the window changed
	// size" - fyne.Window has no resize callback - so it is what drives
	// docking, anchoring and the Form's own Resize event.
	body := container.NewWithoutLayout()
	f.initChildren(f, body, func(size fyne.Size) {
		if f.bg != nil {
			f.bg.Resize(size)
		}
		f.Resize.Fire(f, EventArgs{})
	})
	f.body = body

	// A phone screen or a browser tab is whatever size it is, not the one
	// the form was designed at, so there the form scrolls by default rather
	// than losing the controls that do not fit. A desktop window is sized
	// to the form, so it keeps WinForms' default of no scrolling.
	f.autoScroll = fyne.CurrentDevice().IsMobile() || fyne.CurrentDevice().IsBrowser()
	// WinForms' ClientSize is the whole content area; Fyne pads a window by
	// default, which made every form 8px smaller than it was designed and
	// the designer's canvas a lie by that much at each edge.
	w.SetPadded(false)
	w.SetContent(f.rootContent())
	w.Resize(f.design)
	// Fyne only routes the OS/window-manager close button (or Alt+F4, ...)
	// through SetCloseIntercept - a direct call to window.Close() (which is
	// what Form.Close/CloseWithResult do) bypasses it entirely. So both
	// paths funnel through requestClose here, and Closed is wired once via
	// SetOnClosed, which Close() *does* always trigger - this is what makes
	// Closing cancelable and Closed reliable regardless of how the form closed.
	w.SetOnClosed(func() {
		if f.closed {
			return
		}
		f.closing = false
		f.closed = true
		f.app.hideForm(f)
		f.Closed.Fire(f, EventArgs{})
	})
	w.SetCloseIntercept(func() {
		if f.blockedBy != nil {
			f.activateDialog()
			return
		}
		if f.modal {
			f.requestClose(DialogCancel)
			return
		}
		f.requestClose(f.result)
	})
	f.installKeyboard()

	return f
}

// rootContent is what the window shows: the body, inside a scroller when
// AutoScroll is on, under the hosted-form layer when this is the window
// other forms draw in.
func (f *Form) rootContent() fyne.CanvasObject {
	var content fyne.CanvasObject = f.body
	f.scroll = nil
	if f.autoScroll {
		f.scroll = container.NewScroll(f.body)
		content = f.scroll
	}
	// The strip is outside the scroller: it is the menu button's own space,
	// not part of what the form scrolls.
	if inset := f.menuInset(); inset > 0 {
		content = container.New(layout.NewCustomPaddedLayout(inset, 0, 0, 0), content)
	}
	if f.app.isRoot(f.window) {
		content = f.app.host.content(content)
	}
	return content
}

// onPhone is the one platform question the layout asks - a phone hands out
// the whole screen to one window, has no mouse wheel, and puts a menu where
// the form's first control is. It is a variable so tests can answer it: the
// test driver is not a phone and cannot pretend to be one.
var onPhone = func() bool { return fyne.CurrentDevice().IsMobile() }

// menuInset is the space to keep clear at the top of a form that has a main
// menu on a phone.
//
// A desktop menu bar gets a row of its own above the client area, and Fyne's
// mobile driver gives one to a child window too - its title bar carries the
// menu button beside the title. The main window is the exception: its menu is
// a single hamburger button the driver draws straight over the top-left
// corner of the content, which is exactly where a WinForms layout puts its
// first control. On the showcase that button covered half the first toolbar
// button, leaving "Controls" reading "trols".
//
// Reserving the button's own height puts the menu where a menu bar would be
// and gives the form back its (0,0). Forms without a menu are untouched: the
// driver hides the button, and there is nothing to make room for.
func (f *Form) menuInset() float32 {
	if !f.hasMainMenu || !f.app.isMainWindow(f.window) || !onPhone() {
		return 0
	}
	// The same widget the driver builds, asked for the same size, so a theme
	// with bigger icons or more padding moves the form by what it really costs.
	return widget.NewButtonWithIcon("", theme.MenuIcon(), nil).MinSize().Height
}

// designSize makes the Form a designHost: the size its layout is measured
// against on every platform, whatever size the window actually opens at.
func (f *Form) designSize() fyne.Size { return f.design }

// hostMinSize is what the body reports as its minimum. With AutoScroll on
// it is the design size, which is what makes the scroller show bars when
// the window is smaller than that; off, it is nothing, and the window may
// be any size.
func (f *Form) hostMinSize() fyne.Size {
	if f.autoScroll {
		return f.design
	}
	return fyne.Size{}
}

// AutoScroll mirrors Form.AutoScroll: whether a form smaller than its
// design size scrolls to reach the rest, or clips it. Off by default on the
// desktop, on by default on phones and in the browser - see NewForm.
func (f *Form) AutoScroll() bool { return f.autoScroll }

// SetAutoScroll mirrors Form.AutoScroll = value.
func (f *Form) SetAutoScroll(on bool) {
	if f.autoScroll == on {
		return
	}
	f.autoScroll = on
	f.window.SetContent(f.rootContent())
	f.body.Refresh()
}

// Window exposes the underlying fyne.Window for advanced use (icons, main
// menu, clipboard, ...) that GoForms doesn't wrap directly yet.
func (f *Form) Window() fyne.Window { return f.window }

func (f *Form) clientPadding() Padding { return f.padding }

// Padding mirrors Form.Padding: an inset applied to the client area before
// controls are docked or anchored.
func (f *Form) Padding() Padding { return f.padding }

// SetPadding mirrors Form.Padding = value.
func (f *Form) SetPadding(p Padding) {
	if f.padding != p {
		f.padding = p
		f.PerformLayout()
	}
}

// Text mirrors Form.Text (the title bar caption).
func (f *Form) Text() string     { return f.window.Title() }
func (f *Form) SetText(t string) { f.window.SetTitle(t) }

// ClientSize mirrors Form.ClientSize: the area the controls are laid out
// in. Before the form is first shown that is the size it was designed at.
func (f *Form) ClientSize() fyne.Size {
	if s := f.body.Size(); s.Width > 0 && s.Height > 0 {
		return s
	}
	return f.design
}

// SetClientSize mirrors Form.ClientSize = new Size(w, h): it is the size the
// window opens at and, on platforms where the window is the screen, the
// size the form scrolls to.
func (f *Form) SetClientSize(w, h float32) {
	f.design = fyne.NewSize(w, h)
	f.window.Resize(f.design)
	if f.bg != nil {
		f.bg.Resize(f.design)
	}
	if f.scroll != nil {
		f.body.Refresh()
	}
}

// SetBackColor mirrors Form.BackColor: paints an explicit, theme-independent
// background behind all controls (by default the form has none, and simply
// shows the active theme's background - see NewForm).
func (f *Form) SetBackColor(c color.Color) {
	if c == nil {
		c = color.Transparent
	}
	if f.bg == nil {
		f.bg = canvas.NewRectangle(c)
		f.bg.Resize(f.ClientSize())
		f.body.Objects = append([]fyne.CanvasObject{f.bg}, f.body.Objects...)
		f.body.Refresh()
		return
	}
	f.bg.FillColor = c
	f.bg.Refresh()
}

// CenterOnScreen mirrors StartPosition = FormStartPosition.CenterScreen.
func (f *Form) CenterOnScreen() { f.window.CenterOnScreen() }

// SetFixedSize mirrors FormBorderStyle = FixedSingle (roughly: disables the
// resize grip; GoForms does not emulate every WinForms border style).
func (f *Form) SetFixedSize(fixed bool) { f.window.SetFixedSize(fixed) }

// SetIcon mirrors Form.Icon.
func (f *Form) SetIcon(res fyne.Resource) { f.window.SetIcon(res) }

// SetMainMenu attaches a MenuStrip as the window's top-level menu bar,
// mirroring `this.MainMenuStrip = menuStrip`.
//
// The content is re-applied because on a phone a menu changes the form's
// layout: see menuInset.
func (f *Form) SetMainMenu(m *MenuStrip) {
	if m == nil {
		// `this.MainMenuStrip = null` - the form keeps no menu, and on a
		// phone gets the corner back.
		f.window.SetMainMenu(nil)
	} else {
		f.window.SetMainMenu(m.toFyne())
	}
	if f.hasMainMenu != (m != nil) {
		f.hasMainMenu = m != nil
		f.window.SetContent(f.rootContent())
	}
}

// Show mirrors Form.Show(): displays the form non-modally.
func (f *Form) Show() {
	if !f.prepareShow() {
		return
	}
	f.window.Show()
	f.raiseShown()
}

// raiseShown fires Shown the first time the form is on screen, as WinForms
// does - once, however often it is hidden and shown again.
func (f *Form) raiseShown() {
	if f.shown || f.closing || f.closed {
		return
	}
	f.shown = true
	f.Shown.Fire(f, EventArgs{})
}

// Load may reject the initial state by closing the form. Never reopen the
// native window or raise Shown after that, including for the main form.
func (f *Form) prepareShow() bool {
	if f.closed || f.closing {
		return false
	}
	f.hidden = false
	f.app.showForm(f)
	f.raiseLoad()
	return !f.closed && !f.closing && !f.hidden
}

// raiseLoad fires Load the first time a form is displayed, mirroring
// WinForms, where every form raises Load once when it is first shown - not
// only the one passed to Application.Run.
//
// Hiding and re-showing a form does not raise it again, which is also what
// WinForms does.
func (f *Form) raiseLoad() {
	if f.loaded {
		return
	}
	f.loaded = true
	f.Load.Fire(f, EventArgs{})
}

// Hide mirrors Form.Hide().
func (f *Form) Hide() {
	f.hidden = true
	f.window.Hide()
	f.app.hideForm(f)
}

// Close mirrors Form.Close().
func (f *Form) Close() { f.requestClose(DialogNone) }

// CloseWithResult mirrors setting Form.DialogResult then closing: it records
// the result ShowDialog will return and closes the window.
func (f *Form) CloseWithResult(r DialogResult) {
	f.requestClose(r)
}

// DialogResult mirrors reading Form.DialogResult: what the form closed with,
// or DialogNone while it is still open. ShowDialog returns the same value, so
// this is for the cases ShowDialog cannot cover - a Closed handler asking how
// the form went, or a modeless form the caller never blocked on.
func (f *Form) DialogResult() DialogResult { return f.result }

// requestClose is the single path every close request funnels through
// (the X button/Alt+F4 via SetCloseIntercept, and direct Close/
// CloseWithResult calls) so Closing always gets a chance to cancel and
// f.result is always set before the window - and therefore Closed - actually
// fires. See the SetOnClosed/SetCloseIntercept wiring in NewForm for why this
// indirection is necessary.
func (f *Form) requestClose(r DialogResult) {
	// A Closing handler may itself call Close. The outer request owns the
	// result until it is vetoed or the driver confirms the close.
	if f.closing || f.closed {
		return
	}
	f.closing = true
	args := &CancelEventArgs{}
	f.Closing.Fire(f, args)
	if args.Cancel {
		f.closing = false
		return
	}
	f.result = r
	f.window.Close()
}

// ShowDialogAsync opens the form and calls done once on the UI goroutine,
// after a successful close. It is safe to call directly from a Click
// handler. Other open GoForms forms ignore input until the dialog closes
// or hides. Use Show for independent windows. The title-bar close button
// on a dialog returns DialogCancel, subject to the Closing event.
//
//	dialog.ShowDialogAsync(func(result goforms.DialogResult) {
//	    if result == goforms.DialogOK { refreshCustomers() }
//	})
func (f *Form) ShowDialogAsync(done func(DialogResult)) {
	if f.closed {
		if done != nil {
			done(f.result)
		}
		return
	}
	f.modal = true
	if iw, ok := f.window.(*innerWindow); ok {
		iw.modal = true
	}
	if done != nil {
		var stop func()
		stop = f.Closed.Subscribe(func(any, EventArgs) {
			stop()
			done(f.result)
		})
	}
	f.window.CenterOnScreen()
	f.Show()
}

// ShowDialog waits for a dialog result. Call it only from a worker
// goroutine while the UI loop is running. Use ShowDialogAsync from an
// event handler to avoid blocking the UI.
func (f *Form) ShowDialog() DialogResult {
	result := make(chan DialogResult, 1)
	fyne.Do(func() {
		f.ShowDialogAsync(func(r DialogResult) { result <- r })
	})
	return <-result
}

// BeginInvoke schedules fn on the UI goroutine. Work queued for a form
// that has already closed is discarded. Use this after background I/O.
func (f *Form) BeginInvoke(fn func()) {
	if fn != nil {
		fyne.Do(func() {
			if !f.closed {
				fn()
			}
		})
	}
}
