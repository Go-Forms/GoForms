package goforms

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Walk the real overlay, including a form's rendered items. The tests
// operate on the buttons and entries a user would actually encounter.
func popupControl[T fyne.CanvasObject](t *testing.T, f *Form, match func(T) bool) T {
	t.Helper()
	var find func(fyne.CanvasObject) (T, bool)
	find = func(o fyne.CanvasObject) (T, bool) {
		var zero T
		if o == nil || !o.Visible() {
			return zero, false
		}
		if elem, ok := o.(T); ok && match(elem) {
			return elem, true
		}
		var children []fyne.CanvasObject
		switch v := o.(type) {
		case *fyne.Container:
			children = v.Objects
		case *widget.PopUp:
			children = []fyne.CanvasObject{v.Content}
		case fyne.Widget:
			children = test.WidgetRenderer(v).Objects()
		}
		for _, child := range children {
			if el, ok := find(child); ok {
				return el, true
			}
		}
		return zero, false
	}
	top := f.Window().Canvas().Overlays().Top()
	elem, ok := find(top)
	if !ok {
		t.Fatalf("missing %T on overlay %T", elem, top)
	}
	return elem
}

func dialogButton(t *testing.T, f *Form, label string) *widget.Button {
	t.Helper()
	return popupControl(t, f, func(b *widget.Button) bool { return b.Text == label })
}

func dialogOwner(t *testing.T) *Form {
	t.Helper()
	newHostedApp(t, false)
	f := NewForm("Test", 800, 640)
	f.Show()
	t.Cleanup(f.Close)
	return f
}

func TestMessageBoxReportsOnceAfterDismissal(t *testing.T) {
	f := dialogOwner(t)
	for _, tc := range []struct {
		buttons  MessageBoxButtons
		icon     MessageBoxIcon
		wantIcon fyne.Resource
		label    string
		want     DialogResult
	}{
		{MessageBoxOK, MessageBoxNone, nil, "OK", DialogOK},
		{MessageBoxOK, MessageBoxInformation, theme.InfoIcon(), "OK", DialogOK},
		{MessageBoxOK, MessageBoxError, theme.ErrorIcon(), "OK", DialogOK},
		{MessageBoxOKCancel, MessageBoxQuestion, theme.QuestionIcon(), "OK", DialogOK},
		{MessageBoxOKCancel, MessageBoxWarning, theme.WarningIcon(), dialogText("Cancel", "Отмена"), DialogCancel},
		{MessageBoxYesNo, MessageBoxWarning, theme.WarningIcon(), dialogText("Yes", "Да"), DialogYes},
		{MessageBoxYesNo, MessageBoxQuestion, theme.QuestionIcon(), dialogText("No", "Нет"), DialogNo},
	} {
		calls := 0
		ShowMessageBox(f, "Закрыть форму?", "Конкурс", tc.buttons, tc.icon, func(r DialogResult) {
			calls++
			if r != tc.want || f.Window().Canvas().Overlays().Top() != nil {
				t.Errorf("wrong result %v or overlay still blocking input", r)
			}
		})
		if calls != 0 {
			t.Fatal("reported before user response")
		}
		popupControl(t, f, func(l *widget.Label) bool { return l.Text == "Конкурс" })
		if tc.wantIcon != nil {
			popupControl(t, f, func(i *canvas.Image) bool { return i.Resource != nil && i.Resource.Name() == tc.wantIcon.Name() })
		}
		test.Tap(dialogButton(t, f, tc.label))
		if calls != 1 {
			t.Fatalf("%v fired %d calls", tc.label, calls)
		}
	}
	ShowMessageBox(nil, "", "", MessageBoxOK, MessageBoxNone, nil)
	ShowMessageBox(f, "Done", "", MessageBoxOK, MessageBoxNone, nil)
	test.Tap(dialogButton(t, f, "OK"))
}

func TestInputDialogFocusSubmitAndCancel(t *testing.T) {
	f := dialogOwner(t)
	ShowInputBox(nil, "", "", nil)
	for _, submit := range []bool{false, true} {
		calls := 0
		ShowInputBox(f, "Участник", "Имя", func(text string, ok bool) {
			calls++
			if ok != submit || ok && text != "Пётр" || !ok && text != "" {
				t.Errorf("input %q %v", text, ok)
			}
		})
		e := popupControl(t, f, func(*widget.Entry) bool { return true })
		if f.Window().Canvas().Focused() != e {
			t.Error("name entry did not get focus")
		}
		test.Type(e, "Пётр")
		if submit {
			e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		} else {
			test.Tap(dialogButton(t, f, dialogText("Cancel", "Отмена")))
		}
		if calls != 1 {
			t.Fatalf("submit=%v got %d callbacks", submit, calls)
		}
	}
}

func TestFileDialogsClearPreviousChoicesOnCancel(t *testing.T) {
	f := dialogOwner(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "старый.csv")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	o, s, b := NewOpenFileDialog(), NewSaveFileDialog(), NewFolderBrowserDialog()
	o.FileName, s.FileName, b.SelectedPath = path, path, dir
	o.InitialDirectory, s.InitialDirectory, b.InitialDirectory = dir, dir, dir
	o.Title, s.Title, b.Title = "Открыть список", "Сохранить список", "Выбрать папку"
	o.Filter = FileDialogFilter{Extensions: []string{".csv"}}
	s.DefaultFileName = "new.csv"
	for _, tc := range []struct {
		caption string
		show    func(*Form, func(string, bool))
	}{{o.Title, o.Show}, {s.Title, s.Show}, {b.Title, b.Show}} {
		calls := 0
		tc.show(f, func(path string, ok bool) {
			calls++
			if path != "" || ok {
				t.Errorf("cancel returned %q,%v", path, ok)
			}
		})
		popupControl(t, f, func(l *widget.Label) bool { return l.Text == tc.caption })
		test.Tap(dialogButton(t, f, dialogText("Cancel", "Отмена")))
		if calls != 1 {
			t.Fatalf("want exactly one cancellation, got %d", calls)
		}
	}
	if o.FileName != "" || s.FileName != "" || b.SelectedPath != "" {
		t.Fatal("cancellation retained a previous path")
	}
	if _, err := o.ReadAll(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reopened stale file: %v", err)
	}
	if err := s.WriteAll([]byte("changed")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("wrote stale file: %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
		t.Fatalf("file changed: %q, %v", data, err)
	}
}

func TestSaveFileDialogNativeTargetAndAsyncSnapshot(t *testing.T) {
	f := dialogOwner(t)
	dir := t.TempDir()
	d := NewSaveFileDialog()
	d.InitialDirectory, d.DefaultFileName = dir, "отчёт.csv"
	d.Filter = FileDialogFilter{Extensions: []string{".csv"}}
	result := make(chan error, 1)
	payload := []byte("Ирина;98")
	var picked string
	d.Show(f, func(path string, ok bool) {
		if !ok {
			t.Fatal("valid selection cancelled")
		}
		picked = path
		d.WriteAllAsync(payload, func(err error) { result <- err })
	})
	test.Tap(dialogButton(t, f, dialogText("Save", "Сохранить")))
	payload[0] = '?'
	d.FileName = filepath.Join(dir, "replacement.csv")
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("save completion did not arrive")
	}
	if filepath.Clean(picked) != filepath.Join(dir, d.DefaultFileName) {
		t.Fatalf("path %q", picked)
	}
	if data, err := os.ReadFile(picked); err != nil || string(data) != "Ирина;98" {
		t.Fatalf("snapshot %q, err=%v", data, err)
	}
	if _, err := os.Stat(d.FileName); !os.IsNotExist(err) {
		t.Fatal("wrote to a subsequent selection")
	}
	d.FileName = ""
	d.WriteAllAsync(nil, func(err error) { result <- err })
	select {
	case err := <-result:
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("missing destination: %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("failed save completion did not arrive")
	}
}

func TestBrowserDownloadNameAndFileWritersAreIndependent(t *testing.T) {
	f := dialogOwner(t)
	d := NewSaveFileDialog()
	d.Filter = FileDialogFilter{Extensions: []string{".txt"}}
	for _, tc := range []struct {
		typed, want string
		submit      bool
	}{
		{"ignored", "", false}, {"  ", "download.txt", true}, {"  задача.txt ", "задача.txt", true},
	} {
		d := *d
		calls := 0
		d.askForName(f, func(name string, ok bool) {
			calls++
			if ok != tc.submit || name != tc.want {
				t.Errorf("name=%q ok=%v", name, ok)
			}
		})
		entry := popupControl(t, f, func(*widget.Entry) bool { return true })
		if entry.Text != "download.txt" || entry != f.Window().Canvas().Focused() {
			t.Error("wrong initial name or focus")
		}
		entry.SetText(tc.typed)
		if tc.submit {
			entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		} else {
			test.Tap(dialogButton(t, f, dialogText("Cancel", "Отмена")))
		}
		if calls != 1 || d.download != tc.submit {
			t.Fatal("wrong download result")
		}
	}
	var written [2]string
	files := [2]SaveFileDialog{}
	failure := errors.New("write refused")
	for i := range files {
		files[i].writeBrowserFile = func(data []byte, done func(error)) {
			written[i] = string(data)
			if done != nil {
				done(failure)
			}
		}
	}
	done := make(chan error, 1)
	files[1].WriteAllAsync([]byte("second"), func(e error) { done <- e })
	if err := files[0].WriteAll([]byte("first")); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, failure) {
			t.Fatal("write error lost")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("missing save result")
	}
	if written != [2]string{"first", "second"} {
		t.Fatalf("writers crossed: %v", written)
	}
}

func TestColorPickerSetsValueBeforeRaisingChanged(t *testing.T) {
	f := dialogOwner(t)
	b := NewColorPickerButton("Choose", f)
	b.SetText("Цвет")
	b.SetDialogTitle("Цвет команды")
	f.AddControl(b)
	if b.Text() != "Цвет" {
		t.Fatal("button caption")
	}
	calls := 0
	b.ColorChanged.Handle(func(sender any, _ EventArgs) {
		calls++
		if sender != b || b.SelectedColor == nil {
			t.Error("missing selected color")
		}
	})
	test.Tap(b.w)
	popupControl(t, f, func(l *widget.Label) bool { return l.Text == "Цвет команды" })
	type swatch interface {
		fyne.CanvasObject
		fyne.Tappable
		SetColor(Color)
	}
	test.Tap(popupControl(t, f, func(swatch) bool { return true }))
	if calls != 1 || f.Window().Canvas().Overlays().Top() != nil {
		t.Fatalf("color calls=%d or modal left open", calls)
	}
}
