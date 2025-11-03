package xtraefik

import (
	"errors"
	"fmt"
)

const (
	// UnknownCode is unknown code for error info.
	UnknownCode = 500
	// UnknownReason is unknown reason for error info.
	UnknownReason = ""
	// SupportPackageIsVersion1 this constant should not be referenced by any other code.
	SupportPackageIsVersion1 = true
)

var (
	StatusBadRequest          int = 400 // RFC 7231, 6.5.1
	StatusUnauthorized        int = 401 // RFC 7235, 3.1
	StatusForbidden           int = 403 // RFC 7231, 6.5.3
	StatusNotFound            int = 404 // RFC 7231, 6.5.4
	StatusMethodNotAllowed    int = 405 // RFC 7231, 6.5.5
	StatusInternalServerError int = 500 // RFC 7231, 6.6.1
)

var (
	ReasonNotFound               = "NotFound"
	ReasonInternalServer         = "InternalServerErr"
	ReasonBadRequest             = "BadRequest"
	ReasonUnauthorized           = "Unauthorized"
	ReasonForbidden              = "Forbidden"
	ReasonServiceUnavailable     = "ServiceUnavailable"
	ReasonGatewayTimeout         = "GatewayTimeout"
	ReasonTokenNotExist          = "TokenNotExist"
	ReasonTokenNotMatch          = "TokenNotMatch"
	ReasonTokenExpired           = "TokenExpired"
	ReasonTokenInvalid           = "TokenInvalid"
	ReasonSignatureInvalid       = "SignatureInvalid"
	ReasonNotMatchedActiveDevice = "NotMatchedActiveDevice"
)

type Status struct {
	Code     int32             `json:"code,omitempty"`
	Reason   string            `json:"reason,omitempty"`
	Message  string            `json:"message,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Error is a status error.
type Error struct {
	Status
	cause error
}

func (e *Error) Error() string {
	return fmt.Sprintf("error: code = %d reason = %s message = %s metadata = %v cause = %v", e.Code, e.Reason, e.Message, e.Metadata, e.cause)
}

// Unwrap provides compatibility for Go 1.13 error chains.
func (e *Error) Unwrap() error { return e.cause }

// Is matches each error in the chain with the target value.
func (e *Error) Is(err error) bool {
	if se := new(Error); errors.As(err, &se) {
		return se.Code == e.Code && se.Reason == e.Reason
	}
	return false
}

// WithCause with the underlying cause of the error.
func (e *Error) WithCause(cause error) *Error {
	err := Clone(e)
	err.cause = cause
	return err
}

// WithMetadata with an MD formed by the mapping of key, value.
func (e *Error) WithMetadata(md map[string]string) *Error {
	err := Clone(e)
	err.Metadata = md
	return err
}

// Clone deep clone error to a new error.
func Clone(err *Error) *Error {
	metadata := make(map[string]string, len(err.Metadata))
	for k, v := range err.Metadata {
		metadata[k] = v
	}
	return &Error{
		cause: err.cause,
		Status: Status{
			Code:     err.Code,
			Reason:   err.Reason,
			Message:  err.Message,
			Metadata: metadata,
		},
	}
}

// New returns an error object for the code, message.
func New(code int, reason, message string) *Error {
	return &Error{
		Status: Status{
			Code:    int32(code),
			Message: message,
			Reason:  reason,
		},
	}
}

// Newf New(code fmt.Sprintf(format, a...))
func Newf(code int, reason, format string, a ...interface{}) *Error {
	return New(code, reason, fmt.Sprintf(format, a...))
}

// Errorf returns an error object for the code, message and error info.
func Errorf(code int, reason, format string, a ...interface{}) error {
	return New(code, reason, fmt.Sprintf(format, a...))
}

func NewTokenInvalid(format string, args ...interface{}) error {
	err := Unauthorized(ReasonTokenInvalid, fmt.Sprintf(format, args...))
	return err
}

// BadRequest new BadRequest error that is mapped to a 400 response.
func BadRequest(reason, message string) *Error {
	return New(400, reason, message)
}

// Unauthorized new Unauthorized error that is mapped to a 401 response.
func Unauthorized(reason, message string) *Error {
	return New(401, reason, message)
}

// Forbidden new Forbidden error that is mapped to a 403 response.
func Forbidden(reason, message string) *Error {
	return New(403, reason, message)
}

// NotFound new NotFound error that is mapped to a 404 response.
func NotFound(reason, message string) *Error {
	return New(404, reason, message)
}

// Conflict new Conflict error that is mapped to a 409 response.
func Conflict(reason, message string) *Error {
	return New(409, reason, message)
}

// InternalServer new InternalServer error that is mapped to a 500 response.
func InternalServer(reason, message string) *Error {
	return New(500, reason, message)
}

// ServiceUnavailable new ServiceUnavailable error that is mapped to a HTTP 503 response.
func ServiceUnavailable(reason, message string) *Error {
	return New(503, reason, message)
}

// GatewayTimeout new GatewayTimeout error that is mapped to a HTTP 504 response.
func GatewayTimeout(reason, message string) *Error {
	return New(504, reason, message)
}

// ClientClosed new ClientClosed error that is mapped to a HTTP 499 response.
func ClientClosed(reason, message string) *Error {
	return New(499, reason, message)
}

func NewTokenExpired(format string, args ...interface{}) error {
	err := Unauthorized(ReasonTokenExpired, fmt.Sprintf(format, args...))
	return err
}

func NewTokenNotExist(format string, args ...interface{}) error {
	err := Unauthorized(ReasonTokenNotExist, fmt.Sprintf(format, args...))
	return err
}

func NewTokenNotMatch(format string, args ...interface{}) error {
	err := Unauthorized(ReasonTokenNotMatch, fmt.Sprintf(format, args...))
	return err
}
