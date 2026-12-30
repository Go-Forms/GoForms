package goforms

import (
	"strings"

	"fyne.io/fyne/v2/lang"
)

// SystemLocale may include a region and script, for example ru-RU.
func russianLocale() bool {
	base, _, _ := strings.Cut(lang.SystemLocale().String(), "-")
	return base == "ru"
}

// dialogText supplies the Russian labels missing from the framework's
// original English dialogs without changing the app's translation bundle.
func dialogText(en, ru string) string {
	if russianLocale() {
		return ru
	}
	return en
}
