package activity_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
)

// TestEveryCommentFieldIsInTheFieldList fails when a field of the Comment
// model (its Base) is not printed by any entry of the field list: it sets
// one model field at a time and checks that some entry's value changes.
func TestEveryCommentFieldIsInTheFieldList(t *testing.T) {
	render := func(c activity.Comment) []string {
		var out []string
		for _, f := range activity.CommentFields() {
			b, err := json.Marshal(f.Value(c))
			if err != nil {
				t.Fatalf("marshal %s: %v", f.Name, err)
			}
			out = append(out, string(b))
		}
		return out
	}
	zero := render(activity.Comment{})
	typ := reflect.TypeFor[activity.Base]()
	for i := range typ.NumField() {
		var c activity.Comment
		setNonZero(reflect.ValueOf(&c.Base).Elem().Field(i))
		if slices.Equal(render(c), zero) {
			t.Errorf("Base.%s is in no entry of activity.CommentFields()", typ.Field(i).Name)
		}
	}
	if n := reflect.TypeFor[activity.Comment]().NumField(); n != 1 {
		t.Errorf("Comment has %d fields; this test only walks its Base", n)
	}
}

// setNonZero sets v to a value that is not its zero value.
func setNonZero(v reflect.Value) {
	if v.Type() == reflect.TypeFor[time.Time]() {
		v.Set(reflect.ValueOf(time.Unix(1, 0)))
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		setNonZero(v.Elem())
	case reflect.String:
		v.SetString("x")
	case reflect.Struct:
		setNonZero(v.Field(0))
	case reflect.Invalid, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.Array, reflect.Chan,
		reflect.Func, reflect.Interface, reflect.Map, reflect.Slice, reflect.UnsafePointer:
		panic("setNonZero: unhandled kind " + v.Kind().String())
	default:
		panic("setNonZero: unhandled kind " + v.Kind().String())
	}
}

func TestCommentFieldNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range activity.CommentFields() {
		if seen[f.Name] {
			t.Errorf("field %q is listed twice", f.Name)
		}
		seen[f.Name] = true
	}
}

func TestTheCommentsViewsAreTheSpecsLists(t *testing.T) {
	var concise, all []string
	for _, f := range activity.CommentFields() {
		all = append(all, f.Name)
		if f.Concise {
			concise = append(concise, f.Name)
		}
	}
	wantConcise := []string{"id", "timestamp", "contact", "ticket", "author", "text"}
	wantAll := append(slices.Clone(wantConcise), "created_at", "updated_at", "service", "ticket_user", "ticket_department")
	if !slices.Equal(concise, wantConcise) {
		t.Errorf("concise fields = %v, want %v", concise, wantConcise)
	}
	if !slices.Equal(all, wantAll) {
		t.Errorf("detailed fields = %v, want %v", all, wantAll)
	}
}

// TestEveryEventFieldIsInTheFieldList fails when a field of the Event model
// (its Base or its own) is not printed by any entry of the field list.
func TestEveryEventFieldIsInTheFieldList(t *testing.T) {
	render := func(e activity.Event) []string {
		var out []string
		for _, f := range activity.EventFields() {
			b, err := json.Marshal(f.Value(e))
			if err != nil {
				t.Fatalf("marshal %s: %v", f.Name, err)
			}
			out = append(out, string(b))
		}
		return out
	}
	zero := render(activity.Event{})
	base := reflect.TypeFor[activity.Base]()
	for i := range base.NumField() {
		var e activity.Event
		setNonZero(reflect.ValueOf(&e.Base).Elem().Field(i))
		if slices.Equal(render(e), zero) {
			t.Errorf("Base.%s is in no entry of activity.EventFields()", base.Field(i).Name)
		}
	}
	typ := reflect.TypeFor[activity.Event]()
	for i := 1; i < typ.NumField(); i++ {
		var e activity.Event
		setNonZero(reflect.ValueOf(&e).Elem().Field(i))
		if slices.Equal(render(e), zero) {
			t.Errorf("Event.%s is in no entry of activity.EventFields()", typ.Field(i).Name)
		}
	}
}

func TestEventFieldNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range activity.EventFields() {
		if seen[f.Name] {
			t.Errorf("field %q is listed twice", f.Name)
		}
		seen[f.Name] = true
	}
}

func TestTheEventsViewsAreTheSpecsLists(t *testing.T) {
	var concise, all []string
	for _, f := range activity.EventFields() {
		all = append(all, f.Name)
		if f.Concise {
			concise = append(concise, f.Name)
		}
	}
	wantConcise := []string{"id", "timestamp", "contact", "ticket", "author", "text", "type", "assignment"}
	wantAll := append(slices.Clone(wantConcise), "created_at", "updated_at", "service", "ticket_user", "ticket_department")
	if !slices.Equal(concise, wantConcise) {
		t.Errorf("concise fields = %v, want %v", concise, wantConcise)
	}
	if !slices.Equal(all, wantAll) {
		t.Errorf("detailed fields = %v, want %v", all, wantAll)
	}
}
