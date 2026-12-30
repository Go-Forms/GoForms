package main

import goforms "github.com/Go-Forms/GoForms"

func main() {
	goforms.NewApplication("org.goforms.task")
	goforms.Run(NewMainForm().Form)
}
