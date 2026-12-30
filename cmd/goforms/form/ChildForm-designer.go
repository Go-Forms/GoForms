package form

import goforms "github.com/Go-Forms/GoForms"

type ChildForm struct {
	*goforms.Form
	btnClose *goforms.Button
}

func NewChildForm() *ChildForm {
	f := &ChildForm{Form: goforms.NewForm("ChildForm", 400, 220)}
	f.initializeComponent()
	return f
}

func (f *ChildForm) initializeComponent() {
	f.btnClose = goforms.NewButton("Закрыть")
	f.btnClose.SetBounds(244, 164, 140, 38)
	f.btnClose.SetAnchor(goforms.AnchorBottom | goforms.AnchorRight)
	f.btnClose.Click.Handle(f.btnClose_Click)
	f.AddControl(f.btnClose)
	f.SetCancelButton(f.btnClose)
}
