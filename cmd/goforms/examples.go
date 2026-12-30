package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Go-Forms/GoForms/internal/recipes"
)

// Use the same source files as go doc, including local changes. No
// pre-generated JavaScript, network or graphics driver required.
func localExamples() (map[string]recipes.Example, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		data, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err == nil {
			line, _, _ := strings.Cut(string(data), "\n")
			if strings.TrimSpace(line) == "module github.com/Go-Forms/GoForms" {
				return recipes.Load(root)
			}
			break
		}
		if !os.IsNotExist(err) {
			return nil, err
		}
		next := filepath.Dir(root)
		if next == root {
			break
		}
		root = next
	}
	return nil, fmt.Errorf("запустите команду из папки с исходниками GoForms")
}

func listExamples(args []string, out io.Writer) error {
	examples, err := localExamples()
	if err != nil {
		return err
	}
	filter := ""
	if len(args) != 0 {
		filter = strings.ToLower(strings.TrimSpace(args[0]))
	}
	var ids []string
	for id, sample := range examples {
		if strings.Contains(strings.ToLower(id+" "+sample.Title), filter) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if len(ids) == 0 {
		return fmt.Errorf("по запросу %q нет примеров. Выполните goforms examples для полного списка", filter)
	}
	for _, id := range ids {
		if _, err := fmt.Fprintf(out, "%-32s %s\n", id, examples[id].Title); err != nil {
			return err
		}
	}
	return nil
}

func exampleProgram(id string) ([]source, error) {
	examples, err := localExamples()
	if err != nil {
		return nil, err
	}
	for key, sample := range examples {
		if strings.EqualFold(key, id) {
			return []source{{name: "main.go", data: []byte(sample.Code + "\n")}}, nil
		}
	}
	return nil, fmt.Errorf("нет примера %q. Выполните goforms examples для полного списка", id)
}
