package plans

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
)

func checkDocKeys(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return walkDocKeys(dec, reflect.TypeOf(ghDoc{}))
}

func walkDocKeys(dec *json.Decoder, t reflect.Type) error {
	tok, err := dec.Token()
	if err != nil {
		if err == io.EOF {
			return &ValidationError{Code: CodeInvalidSpec, Msg: "document JSON is 0 bytes (minimum 2 bytes required for object); supply a JSON object.", Err: ErrInvalidSpec}
		}
		return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON token failed (%v) against valid JSON limits; fix JSON syntax.", err), Err: ErrInvalidSpec}
	}
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch v := tok.(type) {
	case string:
		if strings.ContainsRune(v, 0) {
			return &ValidationError{Code: CodeInvalidSpec, Msg: "document JSON string contains NUL byte (0x00, 0 permitted); remove NUL characters.", Err: ErrInvalidSpec}
		}
	case json.Delim:
		switch v {
		case '{':
			return walkDocObject(dec, t)
		case '[':
			return walkDocArray(dec, t)
		}
	}
	return nil
}

func walkDocObject(dec *json.Decoder, t reflect.Type) error {
	seen := map[string]bool{}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON key decode failed (%v) against valid JSON limits; fix JSON syntax.", err), Err: ErrInvalidSpec}
		}
		k, _ := kt.(string)
		if strings.ContainsRune(k, 0) {
			return &ValidationError{Code: CodeInvalidSpec, Msg: "document JSON key contains NUL byte (0x00, 0 permitted); remove NUL characters.", Err: ErrInvalidSpec}
		}
		folded := strings.ToLower(k)
		if seen[folded] {
			return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON key %q repeats an existing key (1 occurrence limit); remove duplicate key.", k), Err: ErrInvalidSpec}
		}
		seen[folded] = true
		var ft reflect.Type
		if t != nil && t.Kind() == reflect.Struct {
			ft = docFieldType(t, k)
			if ft == nil {
				return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON key %q is outside known schema fields (0 unknown keys allowed); fix key spelling or casing.", k), Err: ErrInvalidSpec}
			}
		}
		if err := walkDocKeys(dec, ft); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON object closing failed (%v) against valid JSON limits; close object properly.", err), Err: ErrInvalidSpec}
	}

	return nil
}

func walkDocArray(dec *json.Decoder, t reflect.Type) error {
	var et reflect.Type
	if t != nil && (t.Kind() == reflect.Slice || t.Kind() == reflect.Array) {
		et = t.Elem()
	}
	for dec.More() {
		if err := walkDocKeys(dec, et); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON array closing failed (%v) against valid JSON limits; close array properly.", err), Err: ErrInvalidSpec}
	}
	return nil
}

func docFieldType(t reflect.Type, k string) reflect.Type {
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name == k {
			return t.Field(i).Type
		}
	}
	return nil
}
