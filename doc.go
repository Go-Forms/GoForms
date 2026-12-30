// Package goforms provides WinForms-style forms, controls, events and data
// binding on top of Fyne. Start with NewApplication, NewForm and Run.
//
// Create controls on the UI goroutine. Use Form.AddControls to attach
// several controls in one layout pass. Handle events with Event.Handle or
// Event.Subscribe. Use Form.BeginInvoke to show results of background work
// and Form.ShowDialogAsync to open a child form from an event handler.
//
// See the executable examples in examples/ and the offline API reference in
// site/reference.html or site/ru/reference.html.
package goforms

//go:generate go run ./internal/cmd/gendocs
//go:generate go run ./internal/cmd/gendocs -lang en
