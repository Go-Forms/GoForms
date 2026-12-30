//go:build !formbench

// Run from the GoForms directory with go run ./examples/participants.
package main

import goforms "github.com/Go-Forms/GoForms"

func main() {
	goforms.NewApplication("org.goforms.participants")
	rows, err := readCSV(sample)
	if err != nil {
		panic(err)
	}
	goforms.Run(NewMainForm(rows).Form)
}
