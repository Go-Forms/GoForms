//go:build doccheck

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Expand the numbered defaults and mirrors used in this repository. A new
// kind of placeholder must be covered here before it is shipped.
func snippetPrograms(t *testing.T, root string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".vscode", "goforms.code-snippets"))
	if err != nil {
		t.Fatal(err)
	}
	var snippets map[string]struct {
		Scope, Prefix, Description string
		Body                       []string
	}
	if err := json.Unmarshal(data, &snippets); err != nil {
		t.Fatal(err)
	}
	if len(snippets) == 0 {
		t.Fatal("empty snippet collection")
	}
	slot := regexp.MustCompile(`\$\{([1-9][0-9]*):([^}]+)\}|\$([0-9]+)`)
	programs := make(map[string]string)
	for name, s := range snippets {
		if s.Scope != "go" || !strings.HasPrefix(s.Prefix, "gf") || s.Description == "" || programs[s.Prefix] != "" {
			t.Fatalf("check scope, prefix and description in %q", name)
		}
		defaults := map[string]string{"0": ""}
		body := strings.Join(s.Body, "\n")
		if strings.Count(body, "$0") != 1 {
			t.Fatalf("%s needs one final cursor", name)
		}
		code := slot.ReplaceAllStringFunc(body, func(match string) string {
			m := slot.FindStringSubmatch(match)
			if m[1] != "" {
				defaults[m[1]] = m[2]
				return m[2]
			}
			value, ok := defaults[m[3]]
			if !ok {
				t.Fatalf("unresolved mirror %s in %s", match, name)
			}
			return value
		})
		if strings.Contains(code, "$") {
			t.Fatalf("unsupported placeholder in %s", name)
		}
		const header = "package main\nimport goforms \"github.com/Go-Forms/GoForms\"\n"
		switch s.Prefix {
		case "gfform":
			programs[s.Prefix] = code
		case "gfhandler":
			programs[s.Prefix] = header + "type MainForm struct{*goforms.Form}\n" + code
		default:
			const grid = "grid:=goforms.NewDataGridView(\"ID\",\"Name\",\"Score\")\n"
			prelude := map[string]string{
				"gfclick":  "button:=goforms.NewButton(\"OK\")",
				"gfchange": "text:=goforms.NewTextBox()",
				"gfopen":   "text:=goforms.NewTextBox()",
				"gfsave":   "text:=goforms.NewTextBox()",
				"gfselect": grid,
				"gfrows":   grid + "var rows [][]string",
				"gfbind":   grid + "var records []struct{ID,Score int; Name string}",
			}
			programs[s.Prefix] = header + "func main(){\nform:=goforms.NewForm(\"\",320,240)\n" +
				prelude[s.Prefix] + "\n" + code + "\ngoforms.Run(form)\n}"
		}
	}
	return programs
}
