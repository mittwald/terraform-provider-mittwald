package valueutil

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"reflect"
)

func StringOrNull[T string](s T) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(string(s))
}

func StringPtrOrNull[T ~string](s *T) types.String {
	if s == nil {
		return types.StringNull()
	}
	return types.StringValue(string(*s))
}

// StringPtrOrNil returns a pointer to the string value, or nil if the value is
// null or not yet known (e.g. an unset Optional+Computed attribute on create).
func StringPtrOrNil(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	return v.ValueStringPointer()
}

func StringerOrNull(s fmt.Stringer) types.String {
	if isReallyNil(s) {
		return types.StringNull()
	}
	return types.StringValue(s.String())
}

func isReallyNil(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	case reflect.Array:
		return rv.Len() == 0
	default:
		return false
	}
}
