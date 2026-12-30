package recipes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `package goforms_test
import goforms "github.com/Go-Forms/GoForms"

// Вывести сообщение
func ExampleButton_click() {
	goforms.NewApplication("org.goforms.example")
	form := goforms.NewForm("Пример", 320, 200)

	// A comment in the fragment must be preserved.
	form.SetText("Привет")

	goforms.Run(form)
}
`

func addExample(t *testing.T, dir, file, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadInLiteralPathAndKeepComments(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "[Задание 3]")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	addExample(t, dir, "example_one_test.go", sample)
	addExample(t, dir, "other_test.go", "ignored")
	examples, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	ex := examples["Button_click"]
	if len(examples) != 1 || ex.Title != "Вывести сообщение" || ex.Body != "// A comment in the fragment must be preserved.\nform.SetText(\"Привет\")" {
		t.Fatalf("%#v", examples)
	}
	for _, piece := range []string{"package main", "func main()", "goforms.NewApplication(", "goforms.Run(form)"} {
		if !strings.Contains(ex.Code, piece) {
			t.Fatalf("missing %q in %s", piece, ex.Code)
		}
	}
}

func TestBadExamplesFailBeforePublication(t *testing.T) {
	for name, invalid := range map[string]string{
		"missing directory": "",
		"empty directory":   "",
		"syntax":            "package bad\nfunc",
		"no programs":       "package goforms_test",
		"no title":          strings.Replace(sample, "// Вывести сообщение", "", 1),
		"duplicate":         sample,
		"bad setup":         strings.Replace(sample, "goforms.NewApplication", "goforms.CurrentApplication", 1),
		"missing run":       strings.Replace(sample, "goforms.Run(form)", "form.Show()", 1),
		"unresolved name":   strings.Replace(sample, "form.SetText", "other.SetText", 1),
		"short example":     "package goforms_test\n// Empty\nfunc ExampleButton(){println(42)}",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if name == "missing directory" {
				dir = filepath.Join(dir, "missing")
			}
			if invalid != "" {
				addExample(t, dir, "example_one_test.go", invalid)
			}
			if name == "duplicate" {
				addExample(t, dir, "example_two_test.go", sample)
			}
			if _, err := Load(dir); err == nil {
				t.Fatal("wanted a generation error")
			}
		})
	}
}
