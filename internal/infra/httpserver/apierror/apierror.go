package apierror

const (
	ErrNoValidID      = "none of the provided IDs were valid"
	ErrInternalServer = "something went wrong with your request"
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewAPIError(code int, msg string) *APIError {
	return &APIError{Code: code, Message: msg}
}
