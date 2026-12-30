package goforms

// listBinding owns the lifetime of the two-way selection link. Keep a single
// implementation for the list and the drop-down, including detach on rebind.
type listBinding struct {
	source        *BindingSource
	displayMember string
	links         subscriptions
}

type boundList interface {
	SelectedIndex() int
	SetSelectedIndex(int)
	setBoundItems([]string, int)
	setBoundItem(int, string)
}

func (l *listBinding) bind(b *BindingSource, list boundList, changed *Event[EventArgs]) {
	if b == l.source {
		return
	}
	l.links.disconnect()
	l.source = b
	if b == nil {
		return
	}
	l.links = subscriptions{
		b.ListChanged.Subscribe(func(any, EventArgs) {
			if l.source == b {
				l.refill(list)
			}
		}),
		b.ItemChanged.Subscribe(func(_ any, e BindingItemEventArgs) {
			if l.source == b && (l.displayMember == "" || e.Member == "" || l.displayMember == e.Member) {
				list.setBoundItem(e.Row, b.Field(e.Row, l.displayMember))
			}
		}),
		b.PositionChanged.Subscribe(func(any, EventArgs) {
			if l.source == b && b.Position() != list.SelectedIndex() {
				list.SetSelectedIndex(b.Position())
			}
		}),
		changed.Subscribe(func(any, EventArgs) {
			if l.source == b && list.SelectedIndex() >= 0 {
				b.SetPosition(list.SelectedIndex())
			}
		}),
	}
	l.refill(list)
}

func (l *listBinding) refill(list boundList) {
	if l.source == nil {
		return
	}
	items := make([]string, l.source.Count())
	for i := range items {
		items[i] = l.source.Field(i, l.displayMember)
	}
	list.setBoundItems(items, l.source.Position())
}

// SetDataSource shows one item per record. Selection follows the source
// position in both directions. Pass nil to detach, keeping the items.
func (lb *ListBox) SetDataSource(b *BindingSource) {
	lb.binding.bind(b, lb, &lb.SelectedIndexChanged)
}

// DataSource returns the current source, or nil for an unbound list.
func (lb *ListBox) DataSource() *BindingSource { return lb.binding.source }

// SetDisplayMember names the field to display. The default prints the record.
func (lb *ListBox) SetDisplayMember(member string) {
	lb.binding.displayMember = member
	lb.binding.refill(lb)
}

// DisplayMember returns the field used to label each item.
func (lb *ListBox) DisplayMember() string { return lb.binding.displayMember }

// SetDataSource binds the options and selection to b. Pass nil to detach,
// keeping the current options.
func (cb *ComboBox) SetDataSource(b *BindingSource) {
	cb.binding.bind(b, cb, &cb.SelectedIndexChanged)
}

// DataSource returns the current source, or nil for an unbound drop-down.
func (cb *ComboBox) DataSource() *BindingSource { return cb.binding.source }

// SetDisplayMember names the field to display. The default prints the record.
func (cb *ComboBox) SetDisplayMember(member string) {
	cb.binding.displayMember = member
	cb.binding.refill(cb)
}

// DisplayMember returns the field used to label each item.
func (cb *ComboBox) DisplayMember() string { return cb.binding.displayMember }
