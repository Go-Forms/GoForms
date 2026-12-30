// Package recipes reads runnable Go examples for the reference and the
// command line. It parses Go source without loading a graphics driver,
// importing the library or executing any example.
package recipes

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// Example keeps one complete program and its matching in-form fragment.
type Example struct {
	Title string `json:"title"`
	Code  string `json:"code"`
	Body  string `json:"body"`
}

// Load reads the examples at the root of a GoForms checkout.
func Load(root string) (map[string]Example, error) {
	// Treat square brackets in user-selected directories literally.
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasPrefix(name, "example") && strings.HasSuffix(name, "_test.go") {
			paths = append(paths, filepath.Join(root, name))
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no GoForms examples in %s", root)
	}
	set := token.NewFileSet()
	examples := make([]*ast.File, 0, len(paths))
	for _, path := range paths {
		file, err := parser.ParseFile(set, path, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		examples = append(examples, file)
	}
	result := make(map[string]Example)
	for _, e := range doc.Examples(examples...) {
		key := e.Name
		if key == "" || strings.HasPrefix(key, "_") {
			key = "Package" + key
		}
		if e.Play == nil {
			return nil, fmt.Errorf("example %s must be a self-contained go/doc example", e.Name)
		}
		if _, ok := result[key]; ok {
			return nil, fmt.Errorf("duplicate example %q", key)
		}
		var full bytes.Buffer
		if err := format.Node(&full, set, e.Play); err != nil {
			return nil, err
		}
		// Formatting the bare AST block drops inline comments. Extract the
		// fragment from the same formatted program the reader will copy.
		program := strings.TrimSpace(full.String())
		_, body, found := strings.Cut(program, "\nfunc main() ")
		if !found {
			return nil, fmt.Errorf("example %s needs a main function", key)
		}
		// A fragment belongs inside a user's existing form, before Run.
		// Check the boundaries so we never silently cut off example logic.
		lines := strings.Split(body, "\n")
		if len(lines) < 6 {
			return nil, fmt.Errorf("example %s needs a multiline body", key)
		}
		for i := range lines {
			lines[i] = strings.TrimPrefix(lines[i], "\t")
		}
		if !strings.HasPrefix(lines[1], "goforms.NewApplication(") ||
			!strings.HasPrefix(lines[2], "form := goforms.NewForm(") ||
			lines[len(lines)-2] != "goforms.Run(form)" {
			return nil, fmt.Errorf("example %s needs NewApplication, NewForm and Run(form) around the fragment", key)
		}
		title := strings.TrimSpace(e.Doc)
		if title == "" {
			return nil, fmt.Errorf("example %s needs a title comment", key)
		}
		result[key] = Example{
			Title: title,
			Code:  program,
			Body:  strings.TrimSpace(strings.Join(lines[3:len(lines)-2], "\n")),
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no runnable examples in %s", root)
	}
	return result, nil
}
