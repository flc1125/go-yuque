package yuque

import "encoding/json"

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
