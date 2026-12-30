package goforms

import (
	"fmt"
	"reflect"
)

// BindingSource mirrors System.Windows.Forms.BindingSource: it holds a list
// of records - a slice of structs, or of pointers to them - and a current
// position in it, and keeps the controls bound to it in step.
//
//	mf.bsCustomers = goforms.NewBindingSource()
//	mf.grdCustomers.SetDataSource(mf.bsCustomers)        // one row per record
//	mf.lstCustomers.SetDataSource(mf.bsCustomers)        // one item per record,
//	mf.lstCustomers.SetDisplayMember("Name")             // showing its Name
//	mf.bsCustomers.Bind(mf.txtName, "Text", "Name")      // the current record's Name
//
// and, in the form's own code, once the data is there:
//
//	mf.bsCustomers.SetDataSource(customers)
//
// Selecting a row or an item moves the position, and moving the position
// selects it; typing into a bound TextBox writes the field back. Fields are
// read and written by name through reflection, so only exported fields are
// reachable. A change made to the slice from code is shown after
// ResetBindings, as in WinForms.
type BindingSource struct {
	source   any
	data     reflect.Value
	fields   map[fieldKey][]int
	position int

	// PositionChanged mirrors BindingSource.PositionChanged.
	PositionChanged Event[EventArgs]
	// ListChanged mirrors BindingSource.ListChanged: the records were
	// replaced or ResetBindings was called.
	ListChanged Event[EventArgs]

	// ItemChanged reports a successful field write or ResetCurrentItem.
	ItemChanged Event[BindingItemEventArgs]
	// DataError reports an edit that could not be converted or stored.
	DataError Event[BindingErrorEventArgs]

	bindings []*simpleBinding
}

// BindingItemEventArgs identifies a changed record. An empty Member means
// all fields in the record may have changed.
type BindingItemEventArgs struct {
	EventArgs
	Row    int
	Member string
}

// BindingErrorEventArgs describes a rejected edit. The record still holds
// its last valid value. Value contains the original user input.
type BindingErrorEventArgs struct {
	BindingItemEventArgs
	Value string
	Err   error
}

// NewBindingSource mirrors `new BindingSource()`: empty until SetDataSource.
func NewBindingSource() *BindingSource {
	return &BindingSource{position: -1}
}

// SetDataSource mirrors BindingSource.DataSource = list. list is a slice or
// an array (or a pointer to one) of structs or pointers to structs; a single
// struct is a list of one. To edit a single struct pass its address.
// A nil pointer or nil interface clears the list. The first record becomes current.
func (b *BindingSource) SetDataSource(list any) {
	b.source = list
	b.data = reflect.ValueOf(list)
	if b.data.Kind() == reflect.Pointer {
		if b.data.IsNil() {
			b.data = reflect.Value{}
		} else if k := b.data.Elem().Kind(); k == reflect.Slice || k == reflect.Array {
			// Keep the addressable slice header, so appends made by the
			// caller are visible to Count and ResetBindings.
			b.data = b.data.Elem()
		}
	}
	b.fields = nil
	b.position = -1
	if b.Count() > 0 {
		b.position = 0
	}
	b.ListChanged.Fire(b, EventArgs{})
	b.pushAll()
	b.PositionChanged.Fire(b, EventArgs{})
}

// DataSource mirrors BindingSource.DataSource.
func (b *BindingSource) DataSource() any { return b.source }

// Count mirrors BindingSource.Count.
func (b *BindingSource) Count() int {
	switch b.data.Kind() {
	case reflect.Invalid:
		return 0
	case reflect.Slice, reflect.Array:
		return b.data.Len()
	default:
		return 1
	}
}

func (b *BindingSource) item(i int) reflect.Value {
	if i < 0 || i >= b.Count() {
		return reflect.Value{}
	}
	switch b.data.Kind() {
	case reflect.Slice, reflect.Array:
		return b.data.Index(i)
	default:
		return b.data
	}
}

// Item returns record i, or nil when there is no such record.
func (b *BindingSource) Item(i int) any {
	if v := b.item(i); v.IsValid() {
		return v.Interface()
	}
	return nil
}

// Current mirrors BindingSource.Current: the record at Position, or nil.
func (b *BindingSource) Current() any { return b.Item(b.position) }

// Position mirrors BindingSource.Position; -1 when the list is empty.
func (b *BindingSource) Position() int { return b.position }

func (b *BindingSource) clampedPosition(i int) int {
	if n := b.Count(); n != 0 {
		return max(0, min(i, n-1))
	}
	return -1
}

// SetPosition mirrors BindingSource.Position = i, clamped to the list.
func (b *BindingSource) SetPosition(i int) {
	i = b.clampedPosition(i)
	if i == b.position {
		return
	}
	b.position = i
	b.pushAll()
	b.PositionChanged.Fire(b, EventArgs{})
}

// MoveFirst, MovePrevious, MoveNext and MoveLast mirror their BindingSource
// namesakes.
func (b *BindingSource) MoveFirst()    { b.SetPosition(0) }
func (b *BindingSource) MovePrevious() { b.SetPosition(b.position - 1) }
func (b *BindingSource) MoveNext()     { b.SetPosition(b.position + 1) }
func (b *BindingSource) MoveLast()     { b.SetPosition(b.Count() - 1) }

// listPtr is the slice the source can add to and remove from: the one a
// pointer passed to SetDataSource points at.
func (b *BindingSource) listPtr() (reflect.Value, bool) {
	v := reflect.ValueOf(b.source)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Slice {
		return reflect.Value{}, false
	}
	return v.Elem(), true
}

// AllowNew mirrors BindingSource.AllowNew: records can be added and removed,
// which needs the source to hold the slice by pointer -
// SetDataSource(&customers) - so the slice it grows is the caller's.
func (b *BindingSource) AllowNew() bool {
	_, ok := b.listPtr()
	return ok
}

// AddNew mirrors BindingSource.AddNew: it appends a zero record (a new one,
// for a slice of pointers), makes it current and returns it.
func (b *BindingSource) AddNew() (any, error) {
	list, ok := b.listPtr()
	if !ok {
		return nil, fmt.Errorf("records can only be added to a slice passed by pointer: SetDataSource(&list)")
	}
	elem := list.Type().Elem()
	var rec reflect.Value
	if elem.Kind() == reflect.Pointer {
		rec = reflect.New(elem.Elem())
	} else {
		rec = reflect.Zero(elem)
	}
	list.Set(reflect.Append(list, rec))
	b.position = list.Len() - 1
	b.ListChanged.Fire(b, EventArgs{})
	b.pushAll()
	b.PositionChanged.Fire(b, EventArgs{})
	return rec.Interface(), nil
}

// RemoveAt mirrors BindingSource.RemoveAt.
func (b *BindingSource) RemoveAt(i int) error {
	list, ok := b.listPtr()
	if !ok {
		return fmt.Errorf("records can only be removed from a slice passed by pointer: SetDataSource(&list)")
	}
	if i < 0 || i >= list.Len() {
		return fmt.Errorf("no record %d", i)
	}
	last := list.Len() - 1
	reflect.Copy(list.Slice(i, last), list.Slice(i+1, last+1))
	list.Index(last).SetZero()
	list.SetLen(last)
	if i < b.position {
		b.position--
	}
	if b.position >= list.Len() {
		b.position = list.Len() - 1
	}
	b.ListChanged.Fire(b, EventArgs{})
	b.pushAll()
	b.PositionChanged.Fire(b, EventArgs{})
	return nil
}

// RemoveCurrent deletes the current record. Pass a pointer to a slice
// to SetDataSource before using this method.
func (b *BindingSource) RemoveCurrent() error { return b.RemoveAt(b.position) }

// ResetCurrentItem refreshes only the current record after a direct edit.
func (b *BindingSource) ResetCurrentItem() {
	if b.position >= 0 && b.position < b.Count() {
		b.notifyItem(b.position, "", nil)
	}
}

// ResetBindings mirrors BindingSource.ResetBindings: the list changed in
// code (a record appended, a field edited), so everything bound to it is
// redrawn from the records.
func (b *BindingSource) ResetBindings() { b.ResetBindingsAt(b.position) }

// ResetBindingsAt reloads the list and selects a record in the same pass.
// Use the new index of a stable ID after sorting or filtering. The index
// is clamped like SetPosition. An empty list has position -1.
func (b *BindingSource) ResetBindingsAt(position int) {
	old := b.position
	b.position = b.clampedPosition(position)
	b.ListChanged.Fire(b, EventArgs{})
	b.pushAll()
	if old != b.position {
		b.PositionChanged.Fire(b, EventArgs{})
	}
}

func (b *BindingSource) notifyItem(row int, member string, origin *simpleBinding) {
	if row == b.position {
		for _, sb := range b.bindings {
			if sb != origin && (member == "" || sb.member == member) {
				b.push(sb)
			}
		}
	}
	b.ItemChanged.Fire(b, BindingItemEventArgs{Row: row, Member: member})
}
