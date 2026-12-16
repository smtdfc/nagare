package eventbus

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func DecodePayload[T any](payload Payload) (T, error) {
	var result T
	if payload.Data == nil {
		return result, fmt.Errorf("eventbus: payload data is nil")
	}

	if value, ok := payload.Data.(T); ok {
		return value, nil
	}

	dataValue := reflect.ValueOf(payload.Data)
	dataType := dataValue.Type()
	targetType := reflect.TypeOf((*T)(nil)).Elem()

	if dataValue.Kind() == reflect.Pointer && !dataValue.IsNil() && dataValue.Elem().Type() == targetType {
		return dataValue.Elem().Interface().(T), nil
	}
	if targetType.Kind() == reflect.Pointer && dataType == targetType.Elem() {
		pointer := reflect.New(targetType.Elem())
		pointer.Elem().Set(dataValue)
		return pointer.Interface().(T), nil
	}

	raw, err := json.Marshal(payload.Data)
	if err != nil {
		return result, fmt.Errorf("eventbus: encode payload: %w", err)
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return result, fmt.Errorf("eventbus: decode payload into %T: %w", result, err)
	}

	return result, nil
}
