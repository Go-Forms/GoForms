package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func loadIndex(t *testing.T) (*api, string) {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	index, err := collect(root)
	if err != nil {
		t.Fatal(err)
	}
	return index, root
}

func TestPublishedReference(t *testing.T) {
	index, root := loadIndex(t)
	if todo := missing(index); len(todo) > 0 {
		t.Errorf("undocumented API: %v", todo)
	}
	if err := index.indexExamples(root); err != nil {
		t.Fatal(err)
	}
	data, err := encode(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkFile(filepath.Join(root, destination), data); err != nil {
		t.Error(err)
	}
}

func TestEnglishReference(t *testing.T) {
	index, root := loadIndex(t)
	if err := index.english(); err != nil {
		t.Fatal(err)
	}
	if err := index.indexExamples(root); err != nil {
		t.Fatal(err)
	}
	data, err := encode(index)
	if err != nil {
		t.Fatal(err)
	}
	if err = checkFile(filepath.Join(root, englishDestination), data); err != nil {
		t.Error(err)
	}
}

func TestReferenceLinks(t *testing.T) {
	index, _ := loadIndex(t)
	used := make(map[string]bool)
	for name, page := range index.Types {
		if page.About.Use == "" || page.About.Group == "" {
			t.Errorf("%s is missing help text or a category", name)
		}
		for _, related := range append(strings.Fields(page.About.See), page.Bases...) {
			if _, ok := index.Types[related]; !ok {
				t.Errorf("%s links to unknown type %s", name, related)
			}
		}
		seen := make(map[string]bool)
		for _, m := range page.Members {
			if seen[m.Name] {
				t.Errorf("duplicate %s.%s", name, m.Name)
			}
			seen[m.Name] = true
			used[name+"."+m.Name], used[m.Name] = true, true
			if m.Kind == "event" && index.Types[strings.TrimPrefix(m.Arg, "*")] == nil {
				t.Errorf("%s.%s has unknown event arguments %q", name, m.Name, m.Arg)
			}
		}
	}
	for name := range catalog {
		if index.Types[name] == nil {
			t.Errorf("stale type description %s", name)
		}
	}
	for name := range descriptions {
		if !used[name] {
			t.Errorf("stale member description %s", name)
		}
	}
}

func TestExampleFragments(t *testing.T) {
	index, _ := loadIndex(t)
	if len(index.Examples) == 0 {
		t.Fatal("no examples found")
	}
	for name, ex := range index.Examples {
		if ex.Title == "" || ex.Body == "" {
			t.Errorf("empty title or fragment for %s", name)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), name+".go", ex.Code, 0); err != nil {
			t.Error(err)
		}
		if !strings.HasPrefix(ex.Code, "package main\n") || !strings.Contains(ex.Code, "func main() {") {
			t.Errorf("%s is not a standalone program", name)
		}
		indented := "\t" + strings.ReplaceAll(ex.Body, "\n", "\n\t")
		indented = strings.ReplaceAll(indented, "\n\t\n", "\n\n")
		if !strings.Contains(ex.Code, indented) {
			t.Errorf("%s fragment diverged from the full program", name)
		}
	}
}

func TestStandaloneReferenceIncludesAssetsAndPlainFallback(t *testing.T) {
	index, root := loadIndex(t)
	ex := index.Examples["Button"]
	ex.Code += "\n// </script><script>window.unwanted=true</script>"
	index.Examples["Button"] = ex
	data, err := standalone(root, index)
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	if strings.Count(page, "<script>") != 3 || strings.Count(page, "</script>") != 3 ||
		strings.Contains(page, "../assets/") || strings.Contains(page, "href=\"guide.html\"") || strings.Contains(page, "<script defer src=") {
		t.Fatal("broken script boundary or external asset")
	}
	for _, s := range []string{"<style>", "data:image/svg+xml;base64,", "<noscript><p>", "data:image/jpeg;base64,", "data:image/png;base64,", `id="designer-basics"`, `id="binding"`, "Button.Click", "window.GoFormsAPI", "function createReference", "&lt;/script&gt;"} {
		if !strings.Contains(page, s) {
			t.Errorf("standalone page missing %q", s)
		}
	}
}

func TestEnglishStandaloneReference(t *testing.T) {
	index, root := loadIndex(t)
	if err := index.english(); err != nil {
		t.Fatal(err)
	}
	data, err := standalone(root, index)
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	for _, s := range []string{`lang="en"`, `id="recipe/Form"`, "Press Ctrl+F", "data:image/jpeg;base64,", "GoForms documentation"} {
		if !strings.Contains(page, s) {
			t.Errorf("offline page missing %s", s)
		}
	}
	for _, s := range []string{`src="assets/`, `src="../`, `href="ru/reference.html"`, `<script defer src=`, `href="index.html"`} {
		if strings.Contains(page, s) {
			t.Errorf("external dependency %s", s)
		}
	}
}
