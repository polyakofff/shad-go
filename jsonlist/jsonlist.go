//go:build !solution

package jsonlist

import (
	"encoding/json"
	"io"
	"reflect"
)

func Marshal(w io.Writer, slice interface{}) error {
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: reflect.TypeOf(slice)}
	}

	enc := json.NewEncoder(w)
	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i).Interface()
		if err := enc.Encode(elem); err != nil {
			return err
		}
	}

	return nil
}

func Unmarshal(r io.Reader, slice interface{}) error {
	ptr := reflect.ValueOf(slice)
	if ptr.Kind() != reflect.Ptr || ptr.Elem().Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: reflect.TypeOf(slice)}
	}

	v := ptr.Elem()
	elemType := v.Type().Elem()
	dec := json.NewDecoder(r)

	for {
		elemPtr := reflect.New(elemType)
		if err := dec.Decode(elemPtr.Interface()); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		v.Set(reflect.Append(v, elemPtr.Elem()))
	}

	return nil
}
