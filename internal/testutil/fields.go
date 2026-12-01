package testutil

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"
)

// EveryFieldPrinted fails t when a field of the model T reaches no value of
// values, the values a field list prints for a model: it sets one field at
// a time to a value that is not zero and checks that some printed value
// changes. The fields of an embedded struct (a model's Base) count one by
// one. Each domain keeps its own field list and fixtures; the check is this
// one.
func EveryFieldPrinted[T any](t *testing.T, values func(T) []any) {
	t.Helper()
	render := func(m T) []string {
		var out []string
		for _, v := range values(m) {
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("marshal %v: %v", v, err)
			}
			out = append(out, string(b))
		}
		return out
	}
	var zeroModel T
	zero := render(zeroModel)
	for _, index := range fieldIndexes(reflect.TypeFor[T](), nil) {
		var m T
		f := reflect.ValueOf(&m).Elem().FieldByIndex(index)
		setNonZero(f)
		if slices.Equal(render(m), zero) {
			t.Errorf("%s.%s reaches no entry of its field list", reflect.TypeFor[T]().Name(), reflect.TypeFor[T]().FieldByIndex(index).Name)
		}
	}
}

// fieldIndexes is the index of every field of typ, with the fields of an
// embedded struct in place of the struct.
func fieldIndexes(typ reflect.Type, prefix []int) [][]int {
	var out [][]int
	for i := range typ.NumField() {
		index := append(slices.Clone(prefix), i)
		if f := typ.Field(i); f.Anonymous && f.Type.Kind() == reflect.Struct {
			out = append(out, fieldIndexes(f.Type, index)...)
			continue
		}
		out = append(out, index)
	}
	return out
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
		if v.Type().Elem().Kind() == reflect.Uint8 {
			v.Set(reflect.ValueOf(json.RawMessage("1")).Convert(v.Type()))
			return
		}
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		setNonZero(v.Index(0))
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int:
		v.SetInt(1)
	case reflect.Float64:
		v.SetFloat(1)
	case reflect.Struct:
		setNonZero(v.Field(0))
	case reflect.Invalid, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint,
		reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32,
		reflect.Complex64, reflect.Complex128, reflect.Array, reflect.Chan, reflect.Func,
		reflect.Interface, reflect.Map, reflect.UnsafePointer:
		panic("setNonZero: unhandled kind " + v.Kind().String())
	default:
		panic("setNonZero: unhandled kind " + v.Kind().String())
	}
}
