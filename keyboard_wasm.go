//go:build js && wasm

package goforms

import (
	"runtime/debug"
	"syscall/js"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
)

// glfw-js v0.4.0 tests len(event.key) == 1 in Go bytes before delivering
// TypedRune. A Russian letter is two bytes. Limit this workaround to the
// exact dependency that needs it, so upgrading or replacing glfw-js cannot
// cause double input. Never intercept composition or browser shortcuts.
func needsUnicodeInput() bool {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return false
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/fyne-io/glfw-js" {
			return dep.Replace == nil && dep.Version == "v0.4.0"
		}
	}
	return false
}

func installBrowserKeyboard(f *Form) func() {
	doc := js.Global().Get("document")
	unicodeKeys := needsUnicodeInput()
	if !doc.Truthy() || (!unicodeKeys && f.app.host == nil) {
		return func() {}
	}
	canvas := f.window.Canvas()
	handle := js.FuncOf(func(_ js.Value, args []js.Value) any {
		event := args[0]
		if event.Get("isComposing").Truthy() || event.Get("ctrlKey").Truthy() ||
			event.Get("altKey").Truthy() || event.Get("metaKey").Truthy() {
			return nil
		}
		target := event.Get("target")
		if !target.Truthy() || !(target.Equal(doc.Get("body")) ||
			target.Equal(doc.Get("documentElement")) || target.Equal(doc) ||
			target.Get("tagName").String() == "CANVAS" || target.Get("id").String() == "dummyEntry") {
			return nil
		}
		key := event.Get("key").String()
		if key == "Tab" && f.app.host != nil {
			reverse := event.Get("shiftKey").Truthy()
			fyne.Do(func() { f.app.host.skipTitleButtons(reverse) })
			return nil
		}
		if !unicodeKeys {
			return nil
		}
		r, size := utf8.DecodeRuneInString(key)
		if size <= 1 || size != len(key) || !unicode.IsPrint(r) {
			return nil
		}
		fyne.Do(func() {
			if target := canvas.Focused(); target != nil {
				target.TypedRune(r)
			} else if fn := canvas.OnTypedRune(); fn != nil {
				fn(r)
			}
		})
		return nil
	})
	// Listen after the driver. Its key-up/down handling stays intact.
	window := js.Global()
	window.Call("addEventListener", "keydown", handle)
	return func() {
		window.Call("removeEventListener", "keydown", handle)
		handle.Release()
	}
}
