package apierror

import (
	"encoding/json"
	"fmt"
)

const (
	ErrNoValidID      = "none of the provided IDs were valid"
	ErrInternalServer = "something went wrong with your request"
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Marshall() []byte {
	val, err := json.Marshal(e)
	if err != nil {
		fmt.Printf("error during json.Marshal: %v\n", err)
	}
	return val
}

func NewAPIError(code int, msg string) *APIError {
	return &APIError{Code: code, Message: msg}
}
