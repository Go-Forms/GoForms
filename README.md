<p align="center">
  <img src="site/assets/logo.svg" width="96" alt="">
</p>

<h1 align="center">GoForms</h1>

<p align="center">
  A Windows Forms-style GUI framework for Go.<br>
  <a href="https://go-forms.github.io/GoForms/en/">Website</a> ·
  <a href="https://go-forms.github.io/GoForms/reference.html">Documentation</a> ·
  <a href="https://go-forms.github.io/GoForms/ru/reference.html">Документация на русском</a> ·
  <a href="https://github.com/Go-Forms/GoFormsDesigner">Designer</a> ·
  <a href="https://github.com/Go-Forms/GoFormsShowcase">Showcase</a>
</p>

<p align="center">
  <a href="https://github.com/Go-Forms/GoForms/actions/workflows/ci.yml"><img src="https://github.com/Go-Forms/GoForms/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/go-1.23%2B-00ADD8" alt="Go 1.23+">
  <img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT">
</p>

Build desktop forms in Go with the familiar WinForms workflow. Place controls
with `SetBounds`, handle `button.Click`, and let `Dock` and `Anchor` respond
to resizing. [Fyne](https://fyne.io) provides the window, rendering and input.

**[Быстрый старт и шпаргалка на русском](docs/ru/README.md)** ·
[Приложение «Участники»](examples/participants/README.md) ·
[Замеры производительности](docs/performance.md)

Read the guide, designer instructions, examples and API on one page.
Open **`site/reference.html`** or **`site/ru/reference.html`** in a browser from your local checkout.
Search with `Ctrl+K` or `/`. Try `Button.Click`,
`Rows.AddRange` or `привязка`. Every example can be copied as a complete Go
program or a fragment for an existing form. No web server or network is needed.

## Install v0.5.0

Inside an existing Go module, run `go get github.com/Go-Forms/GoForms@v0.5.0`.
For drag-and-drop editing, install [GoForms Designer](https://marketplace.visualstudio.com/items?itemName=goforms.goforms-designer)
in VS Code and run **GoForms: Quick Start**. The designer starts in Russian.
Use **EN** to switch the workbench to English. See the [release notes](docs/releases/v0.5.0.md)
for changes to data binding, modal dialogs and keyboard input.

## Run from this checkout

Use Go 1.23 or later and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/).
On Windows, check that `gcc --version` works and `go env CGO_ENABLED` prints `1`.
Run each example separately, closing its window before the next command.

```sh
go run ./examples/hello
go run ./examples/participants
```

Use an example as your starting point, with imports and a complete `main`.
Omit the search term to list all examples.

```sh
go run ./cmd/goforms examples DataGridView
go run ./cmd/goforms example DataGridView_batch ./work/grid
go run ./work/grid
```

Start a task in the current module. The generator is optional.

```sh
go run ./cmd/goforms new ./work/task1
go run ./cmd/goforms form DetailsForm ./work/task1
go run ./work/task1
```

`new` creates `main.go`, `MainForm-designer.go` and `MainForm.go` in an empty
directory. `form` adds a pair of files to that package. Call `NewDetailsForm().Show()`
from a handler to display it. Neither command replaces existing files.
`work/` is ignored by this repository. Copy your solution or track it in
your own module if you want to keep it under version control.

## Quick example

```go
package main

import goforms "github.com/Go-Forms/GoForms"

func main() {
	goforms.NewApplication("com.example.myapp")

	form := goforms.NewForm("Hello", 400, 200)
	label := goforms.NewLabel("Hello, World!")
	label.SetBounds(20, 20, 200, 24)
	form.AddControl(label)

	button := goforms.NewButton("Click me")
	button.SetBounds(20, 60, 100, 30)
	button.Click.Handle(func(sender any, e goforms.MouseEventArgs) {
		label.SetText("Clicked!")
	})
	form.AddControl(button)

	goforms.Run(form)
}
```

## Project layout convention

GoForms projects mirror a WinForms solution: one folder per form, each split
into a hand-written half and a designer half, plus a `main.go` that wires
everything up by hand (there is no runtime magic that discovers forms —
you `import` and construct them yourself, exactly like `Program.cs`).

```
YourApp/
  Forms/
    MainForm/
      MainForm.go            <- hand-written: event handlers, business logic
      MainForm-designer.go   <- generated-looking: field decls + layout
    SettingsForm/
      SettingsForm.go
      SettingsForm-designer.go
  main.go
  go.mod                     <- require github.com/Go-Forms/GoForms
```

The `-designer.go` file declares the form's struct (embedding `*goforms.Form`,
plus one field per control) and an `initializeComponent()` method that
constructs every control, sets its bounds, and wires its events to methods
defined in the *other* file:

```go
// MainForm-designer.go
type MainForm struct {
	*goforms.Form
	btnGreet *goforms.Button
}

func NewMainForm() *MainForm {
	mf := &MainForm{Form: goforms.NewForm("Main", 400, 300)}
	mf.initializeComponent()
	return mf
}

func (mf *MainForm) initializeComponent() {
	mf.btnGreet = goforms.NewButton("Greet")
	mf.btnGreet.SetBounds(20, 20, 100, 30)
	mf.btnGreet.Click.Handle(mf.btnGreet_Click)
	mf.AddControl(mf.btnGreet)
}
```

```go
// MainForm.go
func (mf *MainForm) btnGreet_Click(sender any, e goforms.MouseEventArgs) {
	// your logic here
}
```

The [visual designer](docs/designer.md) can rewrite the layout while your
logic stays in the paired Go file. The command-line templates keep the same
two-file convention within one package.

### Adding GoForms to another module

For a published release, run `go get github.com/Go-Forms/GoForms@latest`
inside your module. New features in this checkout may be ahead of that release.
To use the **exact local version** in a sibling project, put your application
code in the sibling directory and run these commands **there**. Skip `go mod init`
if it already has a `go.mod`.

```sh
go mod init example.com/myapp
go mod edit "-require=github.com/Go-Forms/GoForms@v0.5.0"
go mod edit "-replace=github.com/Go-Forms/GoForms=../GoForms"
go mod tidy
go run .
```

The local `replace` selects the source. Keep that folder available or update
the dependency to a published version with the required features before sharing.
See [migration notes and implementation details](docs/architecture.md).

## Architecture

- **`Application`** (`app.go`) — one per process, wraps `fyne.App`.
  `goforms.NewApplication(id)` creates it; `goforms.Run(form)` shows a form
  as the main window and pumps Fyne's event loop (blocks until the app quits).
- **`Form`** (`form.go`) — wraps a `fyne.Window` plus an absolutely-positioned
  `container.NewWithoutLayout` surface. `AddControl`/`RemoveControl`/`Controls()`,
  `Text`/`SetText`, `ClientSize`/`SetClientSize`, `SetBackColor`, `CenterOnScreen`,
  `SetFixedSize`, `SetIcon`, `SetMainMenu`, `Show`/`Hide`/`Close`, and
  `ShowDialogAsync()`/`CloseWithResult()` for dialogs (see below).
  Lifecycle events include `Load`, `Shown`, `Closing` (cancelable via `*CancelEventArgs`),
  `Closed`, `Resize`, `KeyDown`.
- **`Control`** (`control.go`) — the interface every widget implements:
  `Object()`, `Bounds()`/`SetBounds`/`SetLocation`/`SetSize`, `Name`/`Tag`,
  `Visible`/`Enabled`, `SetContextMenu`. **`ControlBase`** is the struct every
  concrete control embeds. See the [extension guide](docs/architecture.md).
- **`ContainerControl`** (`containercontrol.go`) — the base for controls that
  host children *relative to their own top-left corner* rather than the
  form's (Panel, GroupBox, ScrollBox, TabPage): `AddControl`/`RemoveControl`/`Controls()`.
- **`Event[T]`** (`events.go`) — a minimal multicast delegate:
  `event.Handle(func(sender any, args T) { ... })` mirrors `event += handler`,
  `event.Fire(sender, args)` mirrors raising it. `EventArgs` is the base type;
  `CancelEventArgs` (used by `Form.Closing`) is deliberately handled via a
  `*CancelEventArgs` type parameter instead of a value, since `Event[T]` passes
  `T` by value to every handler — a plain `CancelEventArgs` handler couldn't
  report `Cancel = true` back to the raiser otherwise.

### A note on Go vs. C# here

Go has no virtual dispatch through struct embedding. A control that embeds
`ControlBase`/`ContainerControl` and needs extra work on resize (e.g. Panel
resizing its background rectangle, GroupBox resizing its content area) has to
**redeclare** `SetBounds`/`SetSize`/`SetLocation` itself, calling the embedded
type's version first. See `panel.go`, `groupbox.go`, `scrollbox.go`, `splitter.go`,
`statusstrip.go`, `numericupdown.go` for the pattern. If you add a control
with its own chrome that must track its size, copy this pattern — otherwise
your control will silently ignore resizes made through the base type's methods.

## Control catalog

**Input controls:** `Button`, `TextBox` (`NewTextBox`/`NewMultilineTextBox`/`NewPasswordTextBox`),
`CheckBox`, `RadioButton` + `RadioButtonGroup` (mutual exclusivity is opt-in —
GoForms containers have no implicit "same parent = same group" behavior),
`ComboBox`, `ListBox`, `TrackBar` (slider), `NumericUpDown`, `DateTimePicker`
(button + popup calendar), `ColorDialog` / `ColorPickerButton`,
`MaskedTextBox` (WinForms mask characters `0 9 L ? A a & C #`), `CheckedListBox`,
`MonthCalendar`, `DomainUpDown`, `ScrollBar`
(`NewHScrollBar`/`NewVScrollBar`).

**Display controls:** `Label` (canvas-text based, so it honours `Font`,
`ForeColor` and `TextAlign`), `PictureBox` (`LoadFile`/`LoadImage`,
`SizeMode`), `ProgressBar`, `LinkLabel`, `RichTextBox` (Markdown, not RTF —
that is what Fyne's `RichText` parses).

**Containers:** `Panel`, `GroupBox`, `ScrollBox` (viewport + independently
sized, scrollable content area — see below), `TabControl` + `TabPage`,
`Splitter` (`NewHorizontalSplitter`/`NewVerticalSplitter`),
`SplitContainer` (two real `Panel`s plus a draggable bar),
`FlowLayoutPanel` (wrapping flow in any of the four directions) and
`TableLayoutPanel` (grid with `Absolute`/`Percent`/`AutoSize` tracks and
row/column spanning).

**Data/structure controls:** `ListView` (multi-column "Details" view, `widget.Table`-backed),
`DataGridView` (editable grid — see below), `TreeView` + `TreeNode`.

**Menus & chrome:** `MenuStrip` + `TopMenu` + `MenuItem` (`Form.SetMainMenu`),
`ContextMenu` (`Control.SetContextMenu` — see limitation below), `ToolStrip`,
`StatusStrip` + `StatusStripPanel`.

**Dialogs:** `ShowMessageBox` (OK / OK-Cancel / Yes-No), `ShowInputBox`,
`OpenFileDialog`, `SaveFileDialog`, `FolderBrowserDialog`. All of them report
through a callback rather than blocking and returning a `DialogResult`: Fyne
draws dialogs on the UI goroutine, so a blocking call would deadlock the very
thread that has to paint them.

**Non-visual:** `Timer` (`Start`/`Stop`, `Tick` event, runs on a real
`time.Ticker` and marshals back to the UI thread via `fyne.Do`), `ToolTip`
(for controls that raise `MouseEnter` and `MouseLeave`), `ImageList`.

**Layout:** every control has `Anchor` (`AnchorTop|AnchorLeft|...`), `Dock`
(`DockTop`/`Bottom`/`Left`/`Right`/`Fill`) and `Padding`, applied by the
parent whenever it resizes. Anchoring opposite edges stretches instead of
moving, exactly as in WinForms; docked controls carve up the client area
first and anchors are measured against what is left.

Fyne gives no window-resize callback, so all of this rides on a custom
`fyne.Layout` installed on each parent's container — that is also what
raises `Form.Resize`.

**Styling:** `style.go` — `Color` (= `color.Color`), `RGB`/`RGBA` helpers,
`TextAlign`, and `Font` (`Family`, `Size`, `Bold`, `Italic`). Concrete controls expose
`SetFont`, `SetForeColor`, `SetBackColor`, `SetTabIndex` and `SetTabStop`.

The value is always recorded so the designer can read it back, but it only
changes what you *see* on controls that render their own text or background —
`Label`, `GroupBox`'s caption, `Panel`, `FlowLayoutPanel`, `TableLayoutPanel`,
`ScrollBox`. Fyne draws its built-in widgets with the theme's font and colour
and exposes no per-instance override. Ask `control.FontSupported()` rather
than guessing.

### Events and keyboard input

Built-in controls embed `ControlEvents` through `ControlBase`. Here are two handlers.

```go
btn.Click.Handle(func(sender any, e goforms.MouseEventArgs) {
    b := sender.(*goforms.Button)      // sender is the concrete control
    log.Printf("%s clicked at %v,%v", b.Name(), e.X, e.Y)
})

txt.KeyPress.Handle(func(_ any, e goforms.KeyPressEventArgs) {
    log.Printf("typed %q", e.KeyChar)
})
```

| Group | Events |
|---|---|
| Pointer | `Click`, `DoubleClick`, `MouseDown`, `MouseUp`, `MouseMove`, `MouseEnter`, `MouseLeave`, `MouseWheel` |
| Keyboard | `KeyDown`, `KeyUp`, `KeyPress` |
| Focus | `GotFocus`, `LostFocus` |
| Lifecycle | `Resize`, `Move`, `VisibleChanged`, `EnabledChanged` |

Coordinates in `MouseEventArgs` are relative to the control that raised the
event, as in WinForms. `sender` is the concrete control once it has been
added to a Form or container (that is where it learns what it is).

Use `Handle` for a permanent handler. `stop := btn.Click.Subscribe(handler)`
gives you a function to detach the handler. Changes during dispatch take effect
on the next event. For composite widgets use their semantic events such as
`SelectedIndexChanged`, `NodeSelected` or `CellClick`.

`SetTabIndex` and `SetTabStop` control navigation on supported widgets.
`SetAcceptButton` and `SetCancelButton` assign Enter and Escape on a form.
For key filtering, call `form.SetKeyPreview(true)` and set `e.Handled = true`
in `PreviewKeyDown` or `PreviewKeyPress`. Regular `KeyDown` and `KeyPress`
pass copies. The driver can consume Tab, shortcuts and nested widget input.
See [events and threading](docs/events.md).

### GroupBox draws its own frame

`GroupBox` paints its frame directly — five border segments plus the caption,
with the top line interrupted around the text — instead of using Fyne's
`widget.Card`.

`Card` was the obvious shortcut and was wrong twice over: it renders a
rounded, elevated panel with an oversized title that looks nothing like a
group box, and it *insets its content*, so every child was drawn well below
the coordinates it was given. That inset broke `ContainerControl`'s contract
(children are relative to the container's own top-left) and made the visual
designer disagree with the running app.

A child at `SetBounds(10, 20, ...)` now appears at exactly (10, 20) inside
the group box, the same as in a `Panel`. The caption occupies roughly the
top `CaptionHeight()` pixels; the designer draws that strip so you can see
not to place controls under it.

> The frame geometry is a set of plain constants (`groupBoxCaptionX`,
> `groupBoxCaptionGap`, `groupBoxBorderWidth`) rather than theme lookups,
> precisely so `renderGroupBox` in `media/designer.js` can reproduce it
> exactly. Change both together.

### DataGridView: sizing and scrolling

`DataGridView` is the editable, tabular counterpart to `ListView`. Where
`ListView` is a read-only report list, `DataGridView` gives you per-column
sizing policies, per-axis scrolling and in-place cell editing.

```go
grid := goforms.NewDataGridView("Order", "Customer", "Total")
grid.SetBounds(20, 20, 520, 180)
grid.AddRow("1001", "Acme Corp", "$1,240.00")

grid.SetAutoSizeColumnsMode(goforms.SizeFill) // share the width
grid.SetScrollBars(goforms.ScrollBarsVertical)
grid.SetRowHeight(28)

grid.CellValueChanged.Handle(func(sender any, e goforms.GridCellValueEventArgs) {
    log.Printf("row %d col %d: %q -> %q", e.Row, e.Col, e.OldValue, e.NewValue)
})
```

**Column width** (`GridColumn.SizeMode`, or `SetAutoSizeColumnsMode` for all
columns at once):

| Mode | Behavior |
|---|---|
| `SizeFixed` | uses `GridColumn.Width` as-is (the default) |
| `SizeToContent` | measures every cell and takes the widest, clamped to `MinWidth`/`MaxWidth` |
| `SizeFill` | splits the space the other columns left over, in proportion to `FillWeight` |

**Row height:** `SetRowHeight(h)` for a fixed height, or
`SetAutoSizeRowsMode(SizeToContent)` to measure each row's tallest cell
(multi-line values get the room they need). The fixed height always acts as
a floor.

**Scrolling** (`SetScrollBars`) is honored on both axes, but by different
mechanisms, because Fyne's `widget.Table` always owns its own scroll
container and can't have a scrollbar switched off:

- **Horizontal off** — columns are *fitted* into the viewport width. `Fill`
  columns absorb the slack; with none, every column shrinks proportionally,
  never below its `MinWidth`.
- **Vertical off** — the grid grows its own height to fit every row. This
  deliberately makes the control taller than the height passed to
  `SetBounds`, mirroring `DataGridView.AutoSize`; `Bounds()` still reports
  what you set, so the designer round-trips correctly.

**Editing:** cells are editable unless the grid or the column is
`ReadOnly`. Click a cell to select it. Click it again or press F2 to open the editor. `BeginEdit` and `EndEdit` do this from code.
`CellValueChanged` reports user edits. `SetCell` is silent for this event.
On a bound grid it writes through to the model. `TrySetCell` returns conversion
errors to the caller. Use `BindingSource.DataError` for validation feedback.

For bulk loads, call `grid.AddRows(rows...)` or surround a loop with
`grid.BeginUpdate()` and `defer grid.EndUpdate()`. Keep fixed heights and
`SizeFixed` or `SizeFill` for large sets. `SizeToContent` measures cell text.
See [reproducible benchmarks and limitations](docs/performance.md).

### ScrollBox and relative coordinates

`ScrollBox` is the AutoScroll-style container: it has a fixed **viewport**
size (what's visible) and an independently resizable **content** size (call
`SetContentSize(w, h)` to make it larger than the viewport, which is what
makes it scroll). Children you `AddControl` onto it are positioned relative
to the *content area*, never the viewport or the screen — exactly like
`Panel.AutoScroll` in WinForms, where a child's `Location` doesn't change as
the user scrolls.

### Switching between forms

Use `Show()` for an independent form. A handler can open a dialog and keep
processing input with `ShowDialogAsync`. The child calls `CloseWithResult`.

```go
button.Click.Handle(func(any, goforms.MouseEventArgs) {
    dialog := goforms.NewForm("Confirm", 320, 120)
    ok := goforms.NewButton("OK")
    ok.SetBounds(196, 60, 104, 36)
    ok.Click.Handle(func(any, goforms.MouseEventArgs) {
        dialog.CloseWithResult(goforms.DialogOK)
    })
    dialog.AddControl(ok)
    dialog.SetAcceptButton(ok)
    button.SetEnabled(false)
    dialog.ShowDialogAsync(func(result goforms.DialogResult) {
        button.SetEnabled(true)
        if result == goforms.DialogOK {
            label.SetText("Confirmed")
        }
    })
})
```

A modal dialog blocks input to other open GoForms forms on desktop and in the
browser. For an independent window use `Show` and subscribe to `Closed`. `ShowDialog()` waits for a result and is only suitable
for a worker goroutine with a running UI loop. Return background work through
`form.BeginInvoke`. Work queued for an already closed form is discarded.

### Context menus

`SetContextMenu` works on interactive leaf controls, empty container space,
`ListBox`, `ListView`, `TreeView` labels and the `DataGridView` surface.
Right-click keeps the current selection. The active cell editor has its own menu.
Check `ContextMenuSupported()` on the concrete control. See the [list and tree
example](example_tree_test.go).

## Extending and testing GoForms

Start with [the internal design and compatibility notes](docs/architecture.md).
For a custom control in another package embed an existing `*goforms.Button` or
`*goforms.Panel`. For a new built-in widget, follow the interaction and layout
contracts described there.

```sh
go test -tags ci ./...
go test -tags ci,doccheck ./internal/cmd/gendocs
go run ./internal/cmd/gendocs -check
go run ./internal/cmd/gendocs -bundle GoForms-reference.html
node --test internal/cmd/gendocs/reference.test.cjs
```

The first command runs with the software driver. Desktop builds and race
tests also need the platform dependencies. The `-bundle` command writes a standalone, searchable reference
that opens directly from disk. No server or Node.js runtime is required to read it.
