package yuque

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// decodeJSONNumber decodes numeric values that can arrive as JSON strings.
func decodeJSONNumber(data json.RawMessage, target any) error {
	if len(data) == 0 {
		return nil
	}
	var value json.Number
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value == "" {
		return nil
	}
	return json.Unmarshal([]byte(value), target)
}

// oneOrMany accommodates API collections also described as a single object.
type oneOrMany[T any] []T

func (items *oneOrMany[T]) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '{' {
		var item T
		if err := json.Unmarshal(data, &item); err != nil {
			return err
		}
		*items = []T{item}
		return nil
	}

	type list []T
	return json.Unmarshal(data, (*list)(items))
}

// decodeNumericFields normalizes quoted values only for fields declared as
// numeric in the target. Text fields and opaque JSON remain intact.
func decodeNumericFields[T any](data []byte, target *T) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	decl := reflect.TypeFor[T]()
	for field := range decl.Fields() {
		switch field.Type.Kind() {
		case reflect.Int, reflect.Int64, reflect.Float64:
		default:
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		value := fields[name]
		if len(value) == 0 || value[0] != '"' {
			continue
		}
		var number json.Number
		if err := json.Unmarshal(value, &number); err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		fields[name] = json.RawMessage(number)
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, target)
}
