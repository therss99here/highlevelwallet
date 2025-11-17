package errors

import (
	"errors"
	"net/http"
)

// ErrInvalidAmount is returned when an amount is invalid
var ErrInvalidAmount = errors.New("invalid amount: must be greater than zero")

// ErrInsufficientBalance is returned when there's insufficient balance
var ErrInsufficientBalance = errors.New("insufficient balance")

// ErrWalletNotFound is returned when wallet is not found
var ErrWalletNotFound = errors.New("wallet not found")

// ErrInvalidTransactionType is returned when transaction type is invalid
var ErrInvalidTransactionType = errors.New("invalid transaction type")

// HTTPError represents an HTTP error response
type HTTPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ToHTTPError converts a domain error to an HTTP error
func ToHTTPError(err error) (int, *HTTPError) {
	switch err {
	case ErrInvalidAmount:
		return http.StatusBadRequest, &HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		}
	case ErrInsufficientBalance:
		return http.StatusBadRequest, &HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		}
	case ErrWalletNotFound:
		return http.StatusNotFound, &HTTPError{
			Code:    http.StatusNotFound,
			Message: err.Error(),
		}
	default:
		return http.StatusInternalServerError, &HTTPError{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
}
