package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

// indexExamples checks the standalone programs and records which GoForms
// API each one actually uses. An event called Click on a Button must not
// become an example for MenuItem.Click. Include promoted declarations too.
func (a *api) indexExamples(root string) error {
	programs := make(map[string]string, len(a.Examples))
	for id, ex := range a.Examples {
		programs[id] = ex.Code
	}
	a.Usage = make(map[string][]string)
	packageMembers := make(map[string]string)
	for name, page := range a.Types {
		for _, m := range page.Members {
			switch m.Kind {
			case "factory", "function", "const", "var":
				packageMembers[m.Name] = name + "." + m.Name
			}
		}
	}
	return checkPrograms(root, programs, func(id string, info *types.Info) {
		found := make(map[string]bool)
		for _, selection := range info.Selections {
			obj := selection.Obj()
			if !frameworkObject(obj) {
				continue
			}
			receiver := types.Unalias(selection.Recv())
			if p, ok := receiver.(*types.Pointer); ok {
				receiver = types.Unalias(p.Elem())
			}
			if named, ok := receiver.(*types.Named); ok && frameworkObject(named.Obj()) {
				a.markMember(found, named.Obj().Name(), obj.Name())
			}
		}
		for _, obj := range info.Uses {
			if frameworkObject(obj) && obj.Parent() == obj.Pkg().Scope() {
				if key := packageMembers[obj.Name()]; key != "" {
					found[key] = true
				}
			}
		}
		for key := range found {
			a.Usage[key] = append(a.Usage[key], id)
		}
	})
}

func frameworkObject(obj types.Object) bool {
	return obj.Pkg() != nil && obj.Pkg().Path() == "github.com/Go-Forms/GoForms"
}

// Follow the public embedding hierarchy in the same order as the reference.
// An override ends the walk at its own declaration.
func (a *api) markMember(found map[string]bool, receiver, member string) bool {
	p := a.Types[receiver]
	if p == nil {
		return false
	}
	key := receiver + "." + member
	if found[key] {
		return true
	}
	for _, m := range p.Members {
		if m.Name == member {
			found[key] = true
			return true
		}
	}
	for _, base := range p.Bases {
		if a.markMember(found, base, member) {
			found[key] = true
			return true
		}
	}
	return false
}

// A single go list invocation supplies export data for the entire gallery.
// No application is executed. The ci build tag avoids native window drivers.
func checkPrograms(root string, programs map[string]string, visit func(string, *types.Info)) error {
	fs := token.NewFileSet()
	files := make(map[string]*ast.File)
	packages := make(map[string]bool)
	args := []string{"list", "-tags=ci", "-export", "-deps", "-f", "{{.ImportPath}}={{.Export}}"}
	for name, code := range programs {
		file, err := parser.ParseFile(fs, name+".go", code, 0)
		if err != nil {
			return err
		}
		files[name] = file
		for _, imp := range file.Imports {
			pkg, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if !packages[pkg] {
				args = append(args, pkg)
				packages[pkg] = true
			}
		}
	}

	cmd := exec.Command("go", args...)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go list: %w\n%s", err, output)
	}
	exports := make(map[string]string)
	for _, entry := range strings.Split(string(output), "\n") {
		if pkg, path, ok := strings.Cut(strings.TrimSpace(entry), "="); ok {
			exports[pkg] = path
		}
	}
	config := types.Config{Importer: importer.ForCompiler(fs, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		info := &types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection), Uses: make(map[*ast.Ident]types.Object)}
		if _, err := config.Check("examples/"+name, fs, []*ast.File{files[name]}, info); err != nil {
			return err
		}
		if visit != nil {
			visit(name, info)
		}
	}
	return nil
}
