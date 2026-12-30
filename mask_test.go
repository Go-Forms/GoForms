package goforms

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestMaskUnicodeAndOptionalCharacters(t *testing.T) {
	for _, tt := range []struct {
		mask, text  string
		valid, done bool
	}{
		{"LL-00", "ЯЮ-57", true, true},
		{"LL-00", "ЯЮ-", true, false},
		{"LL-00", "Л-32", false, false},
		{"№00", "№12", true, true},
		{"09?#", "3", true, true},
		{"A9-0", "В -7", true, true},
		{"A9-0", "В", true, false},
		{"&C", "🚀", true, true},
		{"LL-00", "Ёж-00а", false, false},
		{"", "без маски", true, true},
	} {
		valid, done := maskState(tt.text, tt.mask)
		if valid != tt.valid || done != tt.done {
			t.Errorf("%q, %q = %v, %v", tt.mask, tt.text, valid, done)
		}
	}
}

func TestSetMaskRechecksCompletion(t *testing.T) {
	test.NewApp()
	m := NewMaskedTextBox("LL-00")
	m.SetText("ЯЯ")
	calls := 0
	m.MaskCompleted.Handle(func(any, EventArgs) {
		calls++
		if calls == 1 {
			m.SetText("АБ")
		}
	})
	m.SetMask("LL")
	m.SetMask("LL")
	m.SetMask("LLL")
	m.SetText("АБВ")
	if calls != 2 || !m.IsMaskCompleted() {
		t.Fatalf("completion transitions = %d, text %q", calls, m.Text())
	}
}
