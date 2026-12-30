package main

import (
	"bytes"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewAndSecondForm(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "задача 1")
	if err := run([]string{"new", dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"form", "DetailsForm", dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.go", "MainForm.go", "MainForm-designer.go", "DetailsForm.go", "DetailsForm-designer.go"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		formatted, err := format.Source(data)
		if err != nil || !bytes.Equal(formatted, data) {
			t.Errorf("%s is not formatted: %v", name, err)
		}
		if !bytes.HasPrefix(data, []byte("package main")) || bytes.Contains(data, []byte("ChildForm")) {
			t.Errorf("incomplete substitution in %s", name)
		}
	}
	if err := run([]string{"new", dir}, io.Discard); err == nil {
		t.Error("overwriting a project was allowed")
	}
	if err := run([]string{"form", "DetailsForm", dir}, io.Discard); err == nil {
		t.Error("overwriting a form was allowed")
	}
}

func TestFormValidatesTargetBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	data := "package windows\n\ntype Editor struct{}\nfunc NewProfile() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "forms.go"), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Editor", "Profile", "wrong", "123", "../Elsewhere", "A/B", "A_test", "Empty Name"} {
		if err := run([]string{"form", name, dir}, io.Discard); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected files: %v, %v", entries, err)
	}
	if err := run([]string{"form", "Карточка", dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "Карточка-designer.go"))
	if err != nil || !strings.Contains(string(got), "package windows") || !strings.Contains(string(got), "func NewКарточка()") {
		t.Fatalf("bad output: %s, %v", got, err)
	}
}

func TestWriteDoesNotReplaceExistingFile(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "old.go")
	if err := os.WriteFile(old, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	err := writeSources(dir, []source{{"new.go", nil}, {"old.go", nil}})
	if err == nil {
		t.Fatal("expected a name conflict")
	}
	if data, err := os.ReadFile(old); err != nil || string(data) != "keep" {
		t.Fatalf("existing file changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "new.go")); !os.IsNotExist(err) {
		t.Fatalf("partial new file was not removed: %v", err)
	}
}

func TestExampleCommands(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"examples", "Таблиц"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "DataGridView") || strings.Contains(out.String(), "ColorPickerButton") {
		t.Fatalf("unexpected search results %s", out.String())
	}
	dir := filepath.Join(t.TempDir(), "Пример")
	if err := run([]string{"example", "../bad", dir}, io.Discard); err == nil {
		t.Error("accepted an unknown example")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("made a directory despite a missing example")
	}
	if err := run([]string{"example", "datagridview_batch", dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "main.go")
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "func main()") || !strings.Contains(string(data), "grid.BeginUpdate()") {
		t.Fatalf("not a complete example: %s (%v)", data, err)
	}
	if err := run([]string{"example", "Button", dir}, io.Discard); err == nil {
		t.Fatal("overwriting an existing program was allowed")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, after) {
		t.Fatal("existing program was changed")
	}
}
