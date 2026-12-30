# Events

An event in GoForms is a small multicast delegate, which is what a C# `event`
is. Register a handler with `Handle`.

```go
btn.Click.Handle(mf.btnSave_Click)      // C#: btn.Click += btnSave_Click;
```

Handlers have the shape `func(sender any, e TArgs)` - the WinForms signature,
with `sender` being the control that raised it.

```go
func (mf *MainForm) btnSave_Click(sender any, e goforms.MouseEventArgs) {
	mf.statusStrip.Panels()[0].SetText("Saved")
}
```

For a temporary subscription, store the function returned by `Subscribe`.
Call it when the subscription ends. Calling it twice is safe.

```go
stop := btn.Click.Subscribe(mf.btnSave_Click)
mf.Closed.Handle(func(any, goforms.EventArgs) { stop() })
```

Handlers run in registration order. A handler added or removed during `Fire`
affects the next event. Keep subscriptions, dispatch and UI state on the same
UI goroutine.

## Common events

The following events are available through `ControlBase`. A composite control
may delegate input to internal widgets. Use `SelectedIndexChanged` on a list,
`NodeSelected` on a tree, and `CellClick` or `SelectionChanged` on a table.

| Event | Argument type |
|---|---|
| `Click`, `DoubleClick` | `MouseEventArgs` |
| `MouseDown`, `MouseUp`, `MouseMove`, `MouseWheel` | `MouseEventArgs` |
| `MouseEnter`, `MouseLeave` | `EventArgs` |
| `KeyDown`, `KeyUp` | `KeyEventArgs` |
| `KeyPress` | `KeyPressEventArgs` |
| `GotFocus`, `LostFocus` | `EventArgs` |
| `Resize`, `Move` | `EventArgs` |
| `VisibleChanged`, `EnabledChanged` | `EventArgs` |

`MouseEventArgs.X`/`Y` are relative to the control that raised the event, as in
WinForms - not to the form and not to the screen. `Clicks` is 1 for a click and
2 for a double click, and `Delta` carries wheel movement.

## Keyboard handling

Set `form.SetAcceptButton(save)` for Enter in a single-line text box and
`form.SetCancelButton(cancel)` for Escape. Multiline text keeps its newline.
A focused button takes precedence. An open grid editor handles Escape first.
Set `TabIndex` per container and `SetTabStop(false)` to skip a focusable leaf
during traversal. A skipped leaf still accepts `Focus()`.

```go
form.SetKeyPreview(true)
form.PreviewKeyDown.Handle(func(_ any, e *goforms.KeyEventArgs) {
    if e.KeyCode == "F2" && code.Focus() {
        code.SelectAll()
        e.Handled = true
    }
})
```

With key preview enabled, the form receives `PreviewKeyDown`, then `KeyDown`,
before the control receives `KeyDown`. A character follows the same sequence
with `PreviewKeyPress` and `KeyPress`. Set `Handled` on a preview pointer
to stop that event. A key and its character are independent. Validate the
final field value to cover paste and programmatic changes. Ordinary events
pass arguments by value.

`ListBox`, `ListView`, `TreeView` and `DataGridView` forward `KeyDown`, `KeyUp`,
`KeyPress`, `GotFocus` and `LostFocus` from their selection surface. Escape
invokes the form’s cancel button unless an editor or preview handled the key.

Selection changes in `ListBox`, `ListView` and `TreeView` report the new item
once. Clearing a selection reports -1 or nil. A context menu on a list row,
a tree label or the grid keeps the selection. See [the menu example](../example_tree_test.go).

Desktop drivers supply current modifiers. Other drivers can fall back to
the last pointer modifiers. The driver may route shortcuts, Tab and input
inside composite widgets separately. See [the complete example](../example_keys_test.go).

## Events a control adds for itself

| Control | Events |
|---|---|
| `TextBox` | `TextChanged` |
| `MaskedTextBox` | `TextChanged`, `MaskCompleted` |
| `CheckBox`, `RadioButton` | `CheckedChanged` |
| `ComboBox`, `ListBox`, `ListView`, `TabControl`, `ViewContainer` | `SelectedIndexChanged` |
| `CheckedListBox` | `ItemCheck` |
| `DomainUpDown` | `SelectedItemChanged` |
| `TrackBar`, `NumericUpDown`, `DateTimePicker`, `ScrollBar` | `ValueChanged` |
| `MonthCalendar` | `DateChanged` |
| `TreeView` | `NodeSelected` |
| `LinkLabel` | `LinkClicked` |
| `ColorPickerButton` | `ColorChanged` |
| `DataGridView` | `CellClick`, `SelectionChanged`, `CellValueChanged`, `RowsChanged`, `CellButtonClick`, `UserAddedRow`, `UserDeletingRow`, `UserDeletedRow` |

## Form lifecycle

```go
mf.Load.Handle(mf.MainForm_Load)         // after construction, before showing
mf.Shown.Handle(mf.MainForm_Shown)       // once, the first time it is on screen
mf.Closing.Handle(mf.MainForm_Closing)   // *CancelEventArgs - set Cancel to veto
mf.Closed.Handle(mf.MainForm_Closed)
mf.Resize.Handle(mf.MainForm_Resize)
```

`Closing` takes a pointer, because a handler has to be able to change it:

```go
func (mf *MainForm) MainForm_Closing(sender any, e *goforms.CancelEventArgs) {
	if mf.dirty {
		e.Cancel = true
	}
}
```

## Where handlers live

Handlers belong in the hand-written half of the form, never in
`*-designer.go`: the designer rewrites that file, and the split is the whole
point of the arrangement.

```
Forms/MainForm/MainForm-designer.go    btn.Click.Handle(mf.btn_Click)   <- the wiring
Forms/MainForm/MainForm.go             func (mf *MainForm) btn_Click(...)  <- the body
```

The visual designer's **Wire** button creates the stub for you in the paired
file and jumps to it. It also names it the WinForms way, `<control>_<Event>`,
and renaming the control renames the handler with it.

## Callbacks that are not events

A `ToolStrip` button takes a function. A `Timer` exposes a normal event.

```go
ts.AddButton("New", mf.newFile)     // func(), no sender or args
tm.Tick.Handle(mf.timer_Tick)       // a normal event
```

`ToolStrip.AddButton` takes a bare `func()` because that is what a toolbar item
is. Pass `nil` for a button that does nothing yet.

## Threads

Handlers run on the UI goroutine, so they may touch controls directly. Work
started on another goroutine may **not** - hand it back first:

```go
go func() {
	result := slowThing()
	mf.BeginInvoke(func() {
		mf.lblResult.SetText(result)   // now on the UI goroutine
	})
}()
```

`BeginInvoke` drops work if the form has closed by the time the callback
runs. Read control values before starting the worker. See the [Fyne UI
goroutine guide](https://docs.fyne.io/started/goroutines/) for the underlying
scheduling rule.

A `Timer` already does this for you. its `Tick` is raised on the UI goroutine.
It also drops a tick rather than queueing it when the previous one has not run
yet, exactly as `WM_TIMER` coalesces - a handler slower than the interval makes
the timer fire less often instead of building a backlog that would make the
whole application unresponsive.

## Cost

Raising an event is a slice walk and a call. What is expensive is what handlers
*do*: every `SetText`, `SetItems` or `Refresh` marks the canvas dirty and costs
a repaint. If something fires continuously - `MouseMove` is the obvious one -
batch the work and paint it on a timer rather than on each event. The showcase's
event log does precisely that, turning hundreds of repaints a second into ten.
