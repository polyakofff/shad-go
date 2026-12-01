//go:build !solution

package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
)

func MakeHandler(service interface{}) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		methodName := strings.TrimPrefix(r.URL.Path, "/")

		method := reflect.ValueOf(service).MethodByName(methodName)
		if !method.IsValid() {
			http.Error(w, "method not found", http.StatusNotFound)
			return
		}

		methodType := method.Type()
		// should be func(ctx context.Context, req *Request) (*Response, error)
		if methodType.NumIn() != 2 || methodType.NumOut() != 2 {
			http.Error(w, "invalid method signature", http.StatusBadRequest)
			return
		}

		reqType := methodType.In(1)
		reqValue := reflect.New(reqType.Elem())

		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(reqValue.Interface()); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		ret := method.Call(
			[]reflect.Value{
				reflect.ValueOf(r.Context()),
				reqValue,
			},
		)

		if !ret[1].IsNil() {
			err := ret[1].Interface().(error)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp := ret[0].Interface()

		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		if err := enc.Encode(resp); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
	})
}

func Call(ctx context.Context, endpoint string, method string, req, rsp interface{}) error {

	url := endpoint + "/" + method

	data, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(resp.Body); err != nil {
			return err
		}
		return fmt.Errorf("%s", buf.String())
	}

	return json.NewDecoder(resp.Body).Decode(rsp)
}
