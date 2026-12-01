package contact_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/contact"
)

// TestEveryModelFieldIsInTheFieldList fails when a field of Contact is not
// printed by any entry of the field list: it sets one model field at a time
// and checks that some entry's value changes.
func TestEveryModelFieldIsInTheFieldList(t *testing.T) {
	render := func(c contact.Contact) []string {
		var out []string
		for _, f := range contact.GetFields() {
			b, err := json.Marshal(f.Value(c))
			if err != nil {
				t.Fatalf("marshal %s: %v", f.Name, err)
			}
			out = append(out, string(b))
		}
		return out
	}
	zero := render(contact.Contact{})
	typ := reflect.TypeFor[contact.Contact]()
	for i := range typ.NumField() {
		var c contact.Contact
		setNonZero(reflect.ValueOf(&c).Elem().Field(i))
		if slices.Equal(render(c), zero) {
			t.Errorf("Contact.%s is in no entry of contact.GetFields()", typ.Field(i).Name)
		}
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
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		if v.Type().Elem().Kind() == reflect.Uint8 {
			v.Set(reflect.ValueOf(json.RawMessage("1")).Convert(v.Type()))
		}
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int:
		v.SetInt(1)
	case reflect.Struct:
		setNonZero(v.Field(0))
	case reflect.Invalid, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint,
		reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32,
		reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.Array, reflect.Chan, reflect.Func,
		reflect.Interface, reflect.Map, reflect.UnsafePointer:
		panic("setNonZero: unhandled kind " + v.Kind().String())
	default:
		panic("setNonZero: unhandled kind " + v.Kind().String())
	}
}

func TestFieldNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range contact.GetFields() {
		if seen[f.Name] {
			t.Errorf("field %q is listed twice", f.Name)
		}
		seen[f.Name] = true
	}
}

func TestTheConciseViewIsTheSpecsList(t *testing.T) {
	var got []string
	for _, f := range contact.Fields() {
		if f.Concise {
			got = append(got, f.Name)
		}
	}
	want := []string{"id", "name", "internal_name", "alternative_name", "type", "phone", "email", "handle",
		"service", "current_ticket", "last_message_at", "last_contact_message_at", "unread", "archived", "visible"}
	if !slices.Equal(got, want) {
		t.Errorf("concise fields = %v, want %v", got, want)
	}
}
