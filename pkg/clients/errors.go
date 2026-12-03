package clients

import "errors"

// ErrorCode returns the code of a wrapped or unwrapped AWS API error.
func ErrorCode(err error) (string, bool) {
	var apiError interface {
		error
		ErrorCode() string
	}
	if !errors.As(err, &apiError) {
		return "", false
	}

	return apiError.ErrorCode(), true
}
