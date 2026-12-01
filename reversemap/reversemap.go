//go:build !solution

package reversemap

import "reflect"

func ReverseMap(forward interface{}) interface{} {
	v := reflect.ValueOf(forward)
	if v.Kind() != reflect.Map {
		panic("ReverseMap: forward is not a map")
	}
	mapType := v.Type()
	keyType := mapType.Key()
	valueType := mapType.Elem()
	reverseType := reflect.MapOf(valueType, keyType)
	reverse := reflect.MakeMap(reverseType)
	for _, key := range v.MapKeys() {
		value := v.MapIndex(key)
		reverse.SetMapIndex(value, key)
	}
	return reverse.Interface()
}
