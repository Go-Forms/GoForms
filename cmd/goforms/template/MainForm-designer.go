package main

import goforms "github.com/Go-Forms/GoForms"

type MainForm struct {
	*goforms.Form
	txtName   *goforms.TextBox
	btnGreet  *goforms.Button
	lblResult *goforms.Label
}

func NewMainForm() *MainForm {
	mf := &MainForm{Form: goforms.NewForm("Первая форма", 500, 140)}
	mf.initializeComponent()
	return mf
}

func (mf *MainForm) initializeComponent() {
	mf.SuspendLayout()

	mf.txtName = goforms.NewTextBox()
	mf.txtName.SetBounds(20, 20, 280, 38)
	mf.txtName.SetPlaceholder("Введите имя")
	mf.txtName.SetAnchor(goforms.AnchorLeft | goforms.AnchorTop | goforms.AnchorRight)
	mf.txtName.SetTabIndex(0)
	mf.AddControl(mf.txtName)

	mf.btnGreet = goforms.NewButton("Поздороваться")
	mf.btnGreet.SetBounds(316, 20, 164, 38)
	mf.btnGreet.SetAnchor(goforms.AnchorTop | goforms.AnchorRight)
	mf.btnGreet.SetTabIndex(1)
	mf.btnGreet.Click.Handle(mf.btnGreet_Click)
	mf.AddControl(mf.btnGreet)

	mf.lblResult = goforms.NewLabel("Введите имя и нажмите Enter")
	mf.lblResult.SetBounds(20, 78, 460, 32)
	mf.lblResult.SetAnchor(goforms.AnchorLeft | goforms.AnchorTop | goforms.AnchorRight)
	mf.AddControl(mf.lblResult)

	mf.SetAcceptButton(mf.btnGreet)
	mf.Shown.Handle(mf.MainForm_Shown)
	mf.ResumeLayout()
}
