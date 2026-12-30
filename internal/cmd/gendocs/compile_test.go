//go:build doccheck

package main

import "testing"

func TestEditorSnippets(t *testing.T) {
	_, root := loadIndex(t)
	if err := checkPrograms(root, snippetPrograms(t, root), nil); err != nil {
		t.Fatal(err)
	}
}
