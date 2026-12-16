package host

import (
	"encoding/json"
	"errors"
	"fmt"
)

func getPayloadData[T any](data any) (*T, error) {
	if data == nil {
		return nil, errors.New("payload data is nil")
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal payload data: %w", err)
	}

	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("unmarshal payload into %T: %w", result, err)
	}

	return &result, nil
}
