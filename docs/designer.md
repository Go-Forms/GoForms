# The visual designer

A VS Code extension that edits `*-designer.go` files as a drag-and-drop canvas,
the way the Visual Studio form designer edits `Form1.Designer.cs`.

It is not a code generator you run once. The file on disk is the model: the
extension parses your Go source, shows it, and writes your edits back into the
same source. Anything it does not recognise is left untouched.

![Editing a GoForms TextBox with the toolbox and outline visible](../site/assets/designer-en.jpg)

## Installing

Install [GoForms Designer](https://marketplace.visualstudio.com/items?itemName=goforms.goforms-designer)
or use the VSIX in the [latest GitHub release](https://github.com/Go-Forms/GoFormsDesigner/releases/latest).
For a named VS Code profile, include `--profile "My profile"`. Go 1.23+
must be on PATH for the first activation. Desktop apps also need a C compiler.

```sh
code --install-extension goforms.goforms-designer
```

Run **GoForms: Quick Start**. Choose a parent folder and a project name.
Press **EN** to change the designer from Russian to English. On an empty
form, click **Add a text box and a button**. Double-click the button,
insert `mf.textBox1.SetText("Hello!")` inside the new handler, save, then
press **Shift+F7** and **Run**. The text appears when you click the button
in the running application.

## Commands

| Command | What it does |
|---|---|
| `GoForms: Create New Project...` | scaffolds `main.go`, `go.mod`, a first form, build tasks and a `.gitignore` |
| `GoForms: New Form...` | adds a `Forms/<Name>/` pair: an empty form, a dialog, an About box, a login form or a splash screen |
| `GoForms: Set as Startup Form` | points `goforms.Run` in `main.go` at the form, swapping the imports |
| `GoForms: Check for Updates...` | asks Go whether GoForms or Go has a newer release, and updates what you tick |
| `GoForms: Open Visual Designer` | opens the canvas for the current file |
| `GoForms: Open as Text` | back to the Go source |
| `GoForms: Tidy Designer File` | runs the cleanup pass on a file edited elsewhere |
| `GoForms: Edit Theme` | opens `<name>-styles.go` as the theme editor |
| `GoForms: Open Theme as Text` | back to the Go source |
| `GoForms: Build...` | asks for a target: desktop, WebAssembly or Android |
| `GoForms: Build for Desktop` | `go build` into `build/desktop/` |
| `GoForms: Run on Desktop` | builds and runs; also the toolbar's play button |
| `GoForms: Build for WebAssembly` | compiles for the browser and assembles `build/wasm/` |
| `GoForms: Serve WebAssembly Build in Browser` | serves that build on a loopback port and opens it |
| `GoForms: Build for Android (APK)` | packages an APK into `build/android/` |
| `GoForms: Install APK on Connected Device (adb)` | installs the newest APK over adb |
| `GoForms: Check Setup` | which Go was found, where it looked, and what is present for each target |
| `GoForms: Set Framework Path...` | points a project at your GoForms checkout |
| `GoForms: Set Android NDK Path...` | for an NDK the search does not cover |
| `GoForms: Set fyne CLI Path...` | likewise for the fyne tool |
| `GoForms: Open Setup Guide` | the bundled guides for Android, fyne and WebAssembly |

Opening any `*-designer.go` gives you the designer by default.

## The theme editor

`<name>-styles.go` holds the one `goforms.Theme` literal that decides how the
whole application looks, and opens as an editor of its own: a picker and a hex
box per colour, numbers for the metrics, and a preview beside them. A field
left unset keeps the toolkit default and is still drawn in the preview as the
default it falls through to, so the preview shows what the theme *will* look
like rather than only what it sets.

![The theme editor with a live preview](../site/assets/theme-ru.jpg)

## The window

The following layout applies to Designer 0.14 and later.

- **Toolbox** on the left. Use **Alt+1**, type a name such as `TextBox` or `поле`, then press Enter. Click the star to pin frequent controls in this workspace. The toolbox also discovers project controls with supported constructors.
- **Canvas** in the middle. Drag controls onto the form or a container. **Alt+0** hides the side panes and restores them on the next press. The tray below holds nonvisual components such as Timer.
- **Properties** on the right. Select a control by name in the object list, edit its bounds, or use **Alt+2** to find a property. A bold value can be reset. Hover to see an explanation and a Go example. Press **Alt+F1** for an offline reference page.
- **Events** via **Alt+3**. Search by name and press Enter in a handler field to create or open the method.
- **Document outline** under the properties. Drag an item to another container or reorder siblings. Drag pane borders to resize them. Double-click a divider to reset it.

## Editing

| Action | How |
|---|---|
| Select | click; Ctrl or Shift click to extend; drag a rectangle on the form, or inside a selected container; `Ctrl+A` for the container's controls |
| Move | drag (a selected container by its ✥); snaps to siblings' edges and centres and the container's sides; Alt drags freely; arrow keys nudge, Ctrl by eight |
| Resize | drag an edge or corner grip, or use Shift+arrows |
| Copy, cut, paste, duplicate | `Ctrl+C` / `Ctrl+X` / `Ctrl+V` / `Ctrl+D` - with everything inside, into another form too |
| Z-order | Bring to Front / Send to Back in the right-click menu |
| Wire the default event | double-click the control (the form: Load) |
| Smart tag | the ◂ on a selected control: Dock in Parent Container, Add Tab, Edit Columns... |
| Delete | `Del` or the toolbar delete button |
| Undo / redo | `Ctrl+Z` / `Ctrl+Y` for files touched by that step |
| Up a level | `Esc`: the container, then the form |
| Unwire an event | ✕ beside it in Events - the method stays in the code |
| Reparent | drag onto a container, or use the **Parent** picker |
| Rename | press `F2` and change **Name** to rename the field and conventional handlers |
| Resize the form | drag the handle at its bottom-right corner |

Deletion is immediate and undoable, which is how the WinForms designer behaves.

## Collections

Controls that own a list of items get an editor for it instead of making you
write the calls by hand:

| Control | Items |
|---|---|
| `ToolStrip` | buttons and separators, each with a click handler |
| `StatusStrip` | panels |
| `TabControl` | tabs |
| `ViewContainer` | pages |
| `TreeView` | nodes, nested with ⇥ / ⇤ |

Rows can be added, renamed, reordered by dragging and deleted. For a ToolStrip
button, the ⚡ button creates the handler method - a bare `func()`, which is
what `AddButton` takes - and → jumps to it afterwards.

## Menus, tool tips, data binding, pictures

These are components: they land on the tray below the form.

- **MenuStrip** and **ContextMenu** - their items are a tree in the property
  panel, each with a click handler (⚡ writes the stub), ✓ to disable it and
  separators; the designer writes the whole menu as one `NewMenuStrip(...)` /
  `NewContextMenu(...)` expression. The form's MenuStrip is its menu bar,
  drawn above the canvas; a control's **contextMenu** property names a
  ContextMenu.
- **ToolTip** - every control gets a "ToolTip on toolTip1" box, written as
  `mf.toolTip1.SetToolTip(mf.btn, "...")` in the control's block.
- **BindingSource** - a grid's, a list's or a combo box's **dataSource**, a
  list's **displayMember**, a grid column's field, and the **(DataBindings)**
  group of a TextBox, CheckBox, NumericUpDown and the like. The smart tag of a
  grid makes its columns from a struct of the project. Give it the records in
  your code: `mf.bindingSource1.SetDataSource(customers)`.
- **Pictures** - **…** beside a PictureBox's `image` or the form's `icon`
  copies the file into the form's `resources/` folder and embeds it:

  ```go
  //go:embed resources/logo.png
  var picLogoImage []byte
  ...
  mf.picLogo.LoadBytes("logo.png", picLogoImage)
  ```

## Containers and their parts

Some containers do not take children directly, and the designer knows it:

- a **SplitContainer** has `Panel1` and `Panel2`; click a half to choose it,
  then drop into it
- a **TabControl** or **ViewContainer** holds controls on a page; click a tab on
  the canvas to design that page

The **Parent** picker in Properties lists every container and every such part
by name, which is the reliable way into a container too small to drop onto.

## What the canvas guarantees

The point of the designer is that the canvas shows what the running form will
look like, so several things are ported from the library rather than
approximated:

- **Docking.** A docked control is drawn where its parent will put it, not at
  its stored coordinates, and is marked with a dashed outline - dragging it has
  no effect, and the outline says so. The rule is a port of `arrangeControls`,
  checked against the real layout by a golden fixture GoForms' own test
  generates.
- **DataGridView sizing.** Column widths and row heights come from a port of
  the runtime's own sizing, checked the same way.
- **Real item lists.** Tabs, tree nodes, toolbar buttons and status panels are
  drawn from the file, not as placeholders.

- **FlowLayoutPanel and TableLayoutPanel.** A flow's children are drawn where
  the flow puts them, and a table's in their cells - ports of the two panels'
  `arrangeCustom`, checked against `TestGoldenPanelLayout`. A drop into a flow
  goes at the place marked in its order; a drop into a table goes to the cell
  under the mouse, the boundaries between its columns and rows drag to resize
  them, and the **Columns and rows** group edits their size types.

## Keeping a hand-written form editable

Generate a main form with `go run ./cmd/goforms new ./work/task1`, then
open `work/task1/MainForm-designer.go`. The [participants form](../examples/participants/MainForm-designer.go)
shows the source shape tested with [Designer 0.13.0](https://github.com/Go-Forms/GoFormsDesigner/tree/5b6840430d7920a05f59a11a1144f441e478e75e).

- Put direct constructor calls and numeric `SetBounds` calls in `initializeComponent`.
- Write the `goforms.Anchor…` flags in `SetAnchor`. Locally named expressions may display incorrectly.
- Use `NewDataGridView("Code", "Name")` and indexed setters such as
  `SetColumnDataPropertyName`. The Go compiler also accepts `NewDataGridViewColumns`,
  but this designer version skips that constructor.
- Keep the data and application logic in the paired Go file.

The [round-trip test](../cmd/goforms/designer_test.go) checks the source
after a real edit with the Designer CLI. See the [verification commands](architecture.md).

## Reading and writing your file

Only the shape the designer understands is touched:

```go
type MainForm struct {
	*goforms.Form
	btn *goforms.Button      // field declarations
}

func (mf *MainForm) initializeComponent() {
	mf.btn = goforms.NewButton("Go")   // construction
	mf.btn.SetBounds(20, 20, 120, 32)              // bounds, properties, event wiring
	mf.AddControl(mf.btn)              // parenting
}
```

A table's children are parented with `AddControlAt` / `AddControlSpanning` when
they have a cell of their own, and its tracks are `SetColumnStyle` /
`SetRowStyle` calls. A control of the project's own is written with its
package's import, which goes again when the last one is removed.

A recognized declaration with an unsupported control may appear as a
read-only placeholder. Source outside the parser's supported syntax may
be omitted from the canvas. Check the source diff when editing such a form.

Edits go through the Go helper, which parses and splices the source rather than
regenerating it, so your formatting and comments survive. The designer checks for unsaved and external edits before it writes.
Save manual changes before editing the same file on the canvas. Undo stops
if the affected source has changed since that step.

Because the helper writes the file directly, VS Code's own undo does not cover
designer edits - the designer keeps its own history, which is what `Ctrl+Z`
uses.
