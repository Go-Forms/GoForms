//go:build !js || !wasm

package goforms

// Native drivers already deliver Unicode characters.
func installBrowserKeyboard(*Form) func() { return func() {} }
