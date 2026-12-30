//go:build designer

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// Exercise the actual editor. A valid Go file can still be unreadable by
// the designer, for example if a constructor or anchor uses an expression
// the editor cannot represent. Only modify files in this test's TempDir.
func TestDesignerRoundTrip(t *testing.T) {
	tool := os.Getenv("GOFORMS_DESIGNER")
	if tool == "" {
		t.Fatal("point GOFORMS_DESIGNER at the built Designer tool")
	}
	work := t.TempDir()
	app := filepath.Join(work, "app")
	for _, args := range [][]string{{"new", app}, {"form", "DetailsForm", app}} {
		if err := run(args, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"MainForm-designer.go", "MainForm.go"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "examples", "participants", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}

	type control struct {
		ID, Type, Parent, Text string
		X, Y, W, H             int
		Supported              bool
		Props, Events          map[string]string
		Columns                []struct {
			Title, DataPropertyName, SizeMode, Align string
			Width                                    int
		}
	}
	for _, tc := range []struct {
		dir, form, target string
		controls          int
	}{
		{app, "MainForm", "btnGreet", 3},
		{app, "DetailsForm", "btnClose", 1},
		{work, "MainForm", "grid", 19},
	} {
		t.Run(tc.target, func(t *testing.T) {
			file := filepath.Join(tc.dir, tc.form+"-designer.go")
			parse := func() map[string]control {
				t.Helper()
				raw, err := exec.Command(tool, "parse", file).Output()
				if err != nil {
					t.Fatalf("parse %s: %v", file, err)
				}
				var model struct{ Controls []control }
				if err := json.Unmarshal(raw, &model); err != nil {
					t.Fatal(err)
				}
				items := make(map[string]control)
				for _, c := range model.Controls {
					if !c.Supported {
						t.Errorf("unrecognized control %s", c.ID)
					}
					items[c.ID] = c
				}
				if len(items) != tc.controls {
					t.Fatalf("expected %d controls, the editor found %d", tc.controls, len(items))
				}
				return items
			}
			before := parse()
			item := before[tc.target]
			if item.W < 3 || item.H < 3 {
				t.Fatalf("missing bounds for %s", tc.target)
			}
			if tc.target == "grid" {
				card := before["card"]
				if card.X != 622 || card.Y != 76 || card.Props["anchor"] != "AnchorTop,AnchorRight" ||
					before["name"].Parent != "card" || before["search"].Events["TextChanged"] != "filterChanged" {
					t.Fatal("card layout, ownership or search handler lost")
				}
				var members []string
				for _, col := range item.Columns {
					members = append(members, col.DataPropertyName)
				}
				if !reflect.DeepEqual(members, []string{"ID", "Name", "Team", "Score"}) {
					t.Fatalf("bound fields = %v", members)
				}
			} else if item.Events["Click"] == "" {
				t.Fatal("button click handler missing")
			}
			item.X++
			item.W--
			before[tc.target] = item
			input, err := json.Marshal([]map[string]any{{
				"op": "setBounds", "id": item.ID, "x": item.X, "y": item.Y, "w": item.W, "h": item.H,
			}})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(tool, "apply", file)
			cmd.Stdin = bytes.NewReader(input)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("apply: %s (%v)", out, err)
			}
			after := parse()
			for id, want := range before {
				if !reflect.DeepEqual(after[id], want) {
					t.Errorf("control %s changed unexpectedly, got %+v, want %+v", id, after[id], want)
				}
			}
		})
	}
}
