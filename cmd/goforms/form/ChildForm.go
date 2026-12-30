package form

import goforms "github.com/Go-Forms/GoForms"

func (f *ChildForm) btnClose_Click(sender any, e goforms.MouseEventArgs) {
	f.CloseWithResult(goforms.DialogCancel)
}
