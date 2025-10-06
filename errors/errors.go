package errors

import (
	"fmt"
	"net/http"
)

type ErrorCode string

const (
	ErrCodeAPIRequest    ErrorCode = "API_REQUEST_ERROR"
	ErrCodeAPIParse      ErrorCode = "API_PARSE_ERROR"
	ErrCodeFileCreate    ErrorCode = "FILE_CREATE_ERROR"
	ErrCodeFileWrite     ErrorCode = "FILE_WRITE_ERROR"
	ErrCodeValidation    ErrorCode = "VALIDATION_ERROR"
	ErrCodeTimeout       ErrorCode = "TIMEOUT_ERROR"
	ErrCodeRetryExceeded ErrorCode = "RETRY_EXCEEDED_ERROR"
)

type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
	Cause   error     `json:"-"`
}

func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func NewAPIRequestError(err error, url string) *AppError {
	return &AppError{
		Code:    ErrCodeAPIRequest,
		Message: "Failed to make API request",
		Details: fmt.Sprintf("URL: %s", url),
		Cause:   err,
	}
}

func NewAPIParseError(err error, response string) *AppError {
	return &AppError{
		Code:    ErrCodeAPIParse,
		Message: "Failed to parse API response",
		Details: fmt.Sprintf("Response: %s", response),
		Cause:   err,
	}
}

func NewFileCreateError(err error, filename string) *AppError {
	return &AppError{
		Code:    ErrCodeFileCreate,
		Message: "Failed to create file",
		Details: fmt.Sprintf("File: %s", filename),
		Cause:   err,
	}
}

func NewFileWriteError(err error, filename string) *AppError {
	return &AppError{
		Code:    ErrCodeFileWrite,
		Message: "Failed to write file",
		Details: fmt.Sprintf("File: %s", filename),
		Cause:   err,
	}
}

func NewValidationError(field string, value interface{}) *AppError {
	return &AppError{
		Code:    ErrCodeValidation,
		Message: "Validation failed",
		Details: fmt.Sprintf("Field: %s, Value: %v", field, value),
	}
}

func NewTimeoutError(operation string, timeout string) *AppError {
	return &AppError{
		Code:    ErrCodeTimeout,
		Message: "Operation timed out",
		Details: fmt.Sprintf("Operation: %s, Timeout: %s", operation, timeout),
	}
}

func IsRetryableError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		switch appErr.Code {
		case ErrCodeAPIRequest, ErrCodeTimeout:
			return true
		}
	}
	return false
}

func GetHTTPStatus(err error) int {
	if appErr, ok := err.(*AppError); ok {
		switch appErr.Code {
		case ErrCodeValidation:
			return http.StatusBadRequest
		case ErrCodeTimeout:
			return http.StatusRequestTimeout
		case ErrCodeFileCreate, ErrCodeFileWrite:
			return http.StatusInternalServerError
		default:
			return http.StatusInternalServerError
		}
	}
	return http.StatusInternalServerError
}
