package goforms

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Cache paths, never the field values. An append can move the backing
// array, and []any may contain records of several types.
type fieldKey struct {
	typ  reflect.Type
	name string
}

func (b *BindingSource) field(record reflect.Value, name string) reflect.Value {
	if record.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	key := fieldKey{record.Type(), name}
	index, found := b.fields[key]
	if !found {
		field, ok := key.typ.FieldByName(name)
		if ok && field.IsExported() {
			index = field.Index
		}
		if b.fields == nil {
			b.fields = make(map[fieldKey][]int)
		}
		b.fields[key] = index
	}
	if len(index) == 0 {
		return reflect.Value{}
	}
	// A promoted field can sit behind a nil embedded pointer.
	v, err := record.FieldByIndexErr(index)
	if err != nil {
		return reflect.Value{}
	}
	return v
}

// record dereferences records in heterogeneous and pointer slices.
func (b *BindingSource) record(i int) (reflect.Value, bool) {
	r := b.item(i)
	if !r.IsValid() {
		return reflect.Value{}, false
	}
	for r.Kind() == reflect.Pointer || r.Kind() == reflect.Interface {
		if r.IsNil() {
			return reflect.Value{}, false
		}
		r = r.Elem()
	}
	return r, true
}

// Field returns the named field of record i as text, the way a grid cell
// shows it. An empty member is the record itself, printed. A time.Time
// displays as YYYY-MM-DD at midnight, RFC 3339 with a time, or "" if zero.
func (b *BindingSource) Field(i int, member string) string {
	r, ok := b.record(i)
	if !ok {
		return ""
	}
	return b.formatField(r, member)
}

func (b *BindingSource) formatField(r reflect.Value, member string) string {
	if member == "" {
		return fmt.Sprint(r.Interface())
	}
	if r.Kind() != reflect.Struct {
		return ""
	}
	f := b.field(r, member)
	if !f.IsValid() || !f.CanInterface() {
		return ""
	}
	// Keep custom formatting for named types (including fmt.Stringer).
	if f.Type().PkgPath() == "" {
		switch f.Kind() {
		case reflect.String:
			return f.String()
		case reflect.Bool:
			return strconv.FormatBool(f.Bool())
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return strconv.FormatInt(f.Int(), 10)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return strconv.FormatUint(f.Uint(), 10)
		}
	} else if f.Type() == reflect.TypeFor[time.Time]() {
		return formatBindingTime(f.Interface().(time.Time))
	}
	return fmt.Sprint(f.Interface())
}

// SetField writes text into the named field of record i, converted to the
// field's type. It fails for a field that is not exported, is of a type
// text does not convert to, or belongs to a record held by value in an
// array passed by value or a single struct passed by value. Errors also
// raise DataError. A successful write refreshes controls showing the field.
// Floating-point fields accept finite numbers with a dot or comma. time.Time
// accepts YYYY-MM-DD, DD.MM.YYYY, RFC 3339 or an empty string (zero time).
func (b *BindingSource) SetField(i int, member, text string) error {
	return b.setField(i, member, text, nil)
}

func (b *BindingSource) setField(i int, member, text string, origin *simpleBinding) error {
	err := b.writeField(i, member, text, origin)
	if origin != nil {
		origin.err = err
	}
	if err != nil {
		b.DataError.Fire(b, BindingErrorEventArgs{
			BindingItemEventArgs: BindingItemEventArgs{Row: i, Member: member},
			Value:                text, Err: err,
		})
		return err
	}
	b.notifyItem(i, member, origin)
	return nil
}

func (b *BindingSource) writeField(i int, member, text string, origin *simpleBinding) error {
	r, ok := b.record(i)
	if !ok {
		return fmt.Errorf("no record %d", i)
	}
	if r.Kind() != reflect.Struct {
		return fmt.Errorf("record %d is a %s, not a struct", i, r.Kind())
	}
	f := b.field(r, member)
	if !f.IsValid() {
		return fmt.Errorf("%s has no field %q", r.Type(), member)
	}
	if !f.CanSet() {
		return fmt.Errorf("%s.%s cannot be written", r.Type(), member)
	}
	switch f.Kind() {
	case reflect.String:
		f.SetString(text)
	case reflect.Bool:
		v, err := strconv.ParseBool(text)
		if err != nil {
			return err
		}
		f.SetBool(v)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v, err := strconv.ParseInt(text, 10, f.Type().Bits())
		if err != nil {
			return err
		}
		f.SetInt(v)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v, err := strconv.ParseUint(text, 10, f.Type().Bits())
		if err != nil {
			return err
		}
		f.SetUint(v)
	case reflect.Float32, reflect.Float64:
		v, err := parseNumericValue(text, f.Type().Bits())
		if err != nil {
			return err
		}
		f.SetFloat(v)
	case reflect.Struct:
		if f.Type() == reflect.TypeFor[time.Time]() {
			if origin != nil && origin.calendar != nil {
				f.Set(reflect.ValueOf(origin.calendar.Value()))
				return nil
			}
			d, err := parseBindingTime(text, f.Interface().(time.Time).Location())
			if err != nil {
				return err
			}
			f.Set(reflect.ValueOf(d))
			return nil
		}
		fallthrough
	default:
		return fmt.Errorf("%s.%s is a %s, which text does not convert to", r.Type(), member, f.Kind())
	}
	return nil
}

func formatBindingTime(d time.Time) string {
	if d.IsZero() {
		return ""
	}
	if d.Hour() == 0 && d.Minute() == 0 && d.Second() == 0 && d.Nanosecond() == 0 {
		return d.Format(time.DateOnly)
	}
	return d.Format(time.RFC3339Nano)
}

func parseBindingTime(text string, loc *time.Location) (time.Time, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return time.Time{}, nil
	}
	layout := time.RFC3339Nano
	if len(s) == len(time.DateOnly) {
		layout = time.DateOnly
		if s[2] == '.' {
			layout = "02.01.2006"
		}
	}
	return time.ParseInLocation(layout, s, loc)
}

func (b *BindingSource) calendarValue(member string) time.Time {
	r, ok := b.record(b.position)
	if !ok {
		return time.Time{}
	}
	f := b.field(r, member)
	if f.IsValid() && f.CanInterface() {
		if date, ok := f.Interface().(time.Time); ok {
			return date
		}
		if f.Kind() == reflect.String {
			d, _ := parseBindingTime(f.String(), time.UTC)
			return d
		}
	}
	return time.Time{}
}
