// Command goforms creates ordinary Go files in an existing module.
// It does not need a display, a compiler for C, or a network connection.
package main

import (
	"embed"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed template/*.go form/*.go
var templates embed.FS

const usage = `GoForms создаёт исходники в существующем модуле Go.

  goforms new <папка>           Создать приложение в пустой папке
  goforms form <Имя> <папка>    Добавить форму к приложению
  goforms examples [поиск]      Найти примеры по типу или названию
  goforms example <код> <папка> Записать пример в новую папку

Из корня GoForms выполните
  go run ./cmd/goforms new ./work/task1
  go run ./cmd/goforms form DetailsForm ./work/task1
  go run ./work/task1

  go run ./cmd/goforms examples таблиц
  go run ./cmd/goforms example DataGridView_batch ./work/grid
  go run ./work/grid
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(out, usage)
		return nil
	}
	var files []source
	var dir string
	var err error
	switch {
	case args[0] == "examples" && len(args) <= 2:
		return listExamples(args[1:], out)
	case args[0] == "new" && len(args) == 2, args[0] == "example" && len(args) == 3:
		dir = args[len(args)-1]
		if err := requireEmpty(dir); err != nil {
			return err
		}
		if args[0] == "example" {
			files, err = exampleProgram(args[1])
		} else {
			files, err = render("template", "main", "")
		}
	case args[0] == "form" && len(args) == 3:
		name := args[1]
		if !token.IsIdentifier(name) || !ast.IsExported(name) || !filepath.IsLocal(name+".go") ||
			strings.HasSuffix(name, "_test") {
			return fmt.Errorf("недопустимое имя формы %q. Используйте имя типа Go с заглавной буквы, например DetailsForm", name)
		}
		dir = args[2]
		pkg, readErr := targetPackage(dir, name)
		if readErr != nil {
			return readErr
		}
		files, err = render("form", pkg, name)
	default:
		return fmt.Errorf("проверьте аргументы команды\n%s", usage)
	}
	if err != nil {
		return err
	}
	if err := writeSources(dir, files); err != nil {
		return err
	}
	for _, file := range files {
		fmt.Fprintln(out, filepath.Join(dir, file.name))
	}
	return nil
}

func requireEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("папка %q уже содержит файлы. Укажите пустую папку", dir)
	}
	return nil
}

// Check both declarations before creating any files. A case-insensitive
// collision is also rejected to keep the project portable to Windows.
func targetPackage(dir, name string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	pkg := ""
	for _, entry := range entries {
		file := entry.Name()
		if strings.EqualFold(file, name+".go") || strings.EqualFold(file, name+"-designer.go") {
			return "", fmt.Errorf("файл %s уже существует", file)
		}
		if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") ||
			strings.HasPrefix(file, "_") || strings.HasPrefix(file, ".") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file), nil, parser.SkipObjectResolution)
		if err != nil {
			return "", err
		}
		if pkg != "" && pkg != f.Name.Name {
			return "", fmt.Errorf("в папке %q несколько пакетов", dir)
		}
		pkg = f.Name.Name
		for _, identifier := range []string{name, "New" + name} {
			if declared(f, identifier) {
				return "", fmt.Errorf("%s уже объявлен в %s", identifier, file)
			}
		}
	}
	if pkg == "" {
		return "", fmt.Errorf("в папке %q нет исходников приложения. Сначала выполните goforms new", dir)
	}
	return pkg, nil
}

func declared(file *ast.File, name string) bool {
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == name {
				return true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					if spec.Name.Name == name {
						return true
					}
				case *ast.ValueSpec:
					for _, id := range spec.Names {
						if id.Name == name {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

type source struct {
	name string
	data []byte
}

func render(folder, pkg, name string) ([]source, error) {
	entries, err := templates.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var files []source
	for _, entry := range entries {
		file := entry.Name()
		data, err := templates.ReadFile(folder + "/" + file)
		if err != nil {
			return nil, err
		}
		if folder == "form" {
			file = strings.Replace(file, "ChildForm", name, 1)
			src := strings.ReplaceAll(string(data), "ChildForm", name)
			src = strings.Replace(src, "package form", "package "+pkg, 1)
			data, err = format.Source([]byte(src))
			if err != nil {
				return nil, err
			}
		}
		files = append(files, source{file, data})
	}
	return files, nil
}

// A failed second or third write must not leave a half-created form.
// O_EXCL also protects files that appear after the directory check.
func writeSources(dir string, files []source) (err error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	var created []string
	defer func() {
		if err != nil {
			for _, path := range created {
				_ = os.Remove(path)
			}
		}
	}()
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		created = append(created, path)
		_, writeErr := f.Write(file.data)
		closeErr := f.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
