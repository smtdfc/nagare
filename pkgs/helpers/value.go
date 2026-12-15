package helpers

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"reflect"
	"slices"
)

func GetOrDefault[T any](value *T, d T) T {
	if value == nil {
		return d
	}

	return *value
}

func ShortHash(s string) string {
	hash := sha256.Sum256([]byte(s))
	return hex.EncodeToString(hash[:])[:8]
}

func StringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	return slices.Equal(a, b)
}

func StringMapEqual(a, b map[string]string) bool {
	return reflect.DeepEqual(a, b)
}

func Base64(value string) string {
	return base64.StdEncoding.EncodeToString([]byte(value))
}
