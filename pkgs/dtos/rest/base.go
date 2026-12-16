package rest

type ApiResponse[T any] struct {
	IsSuccess bool              `json:"is_success"`
	Data      T                 `json:"data"`
	Error     *ApiResponseError `json:"error"`
}

type ApiResponseError struct {
	Message string `json:"message"`
}

type Method string

const (
	GET    Method = "GET"
	POST   Method = "POST"
	PUT    Method = "PUT"
	PATCH  Method = "PATCH"
	DELETE Method = "DELETE"
)
