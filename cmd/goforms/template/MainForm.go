package main

import (
	"strings"

	goforms "github.com/Go-Forms/GoForms"
)

func (mf *MainForm) MainForm_Shown(sender any, e goforms.EventArgs) {
	mf.txtName.Focus()
}

func (mf *MainForm) btnGreet_Click(sender any, e goforms.MouseEventArgs) {
	name := strings.TrimSpace(mf.txtName.Text())
	if name == "" {
		mf.lblResult.SetText("Сначала введите имя")
		mf.txtName.Focus()
		return
	}
	mf.lblResult.SetText("Здравствуйте, " + name + "!")
	mf.txtName.SelectAll()
	mf.txtName.Focus()
}
