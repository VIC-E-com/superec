package superec

import "fmt"

type ErrorCode string

const (
	CodeJSON       ErrorCode = "invalid-json"
	CodeSize       ErrorCode = "size-limit"
	CodeEncoding   ErrorCode = "invalid-utf8"
	CodeEnvelope   ErrorCode = "invalid-envelope"
	CodeVersion    ErrorCode = "unsupported-version"
	CodeCapability ErrorCode = "unsupported-capability"
	CodeTrust      ErrorCode = "invalid-trust-semantics"
	CodeWorkspace  ErrorCode = "invalid-workspace"
	CodeGraph      ErrorCode = "invalid-graph"
	CodePath       ErrorCode = "unsafe-path"
	CodeIntegrity  ErrorCode = "invalid-integrity"
	CodeCanonical  ErrorCode = "canonicalization-failed"
)

type ValidationError struct {
	Code    ErrorCode `json:"code"`
	Path    string    `json:"path,omitempty"`
	Message string    `json:"message"`
	Cause   error     `json:"-"`
}

func (e *ValidationError) Error() string {
	if e == nil {
		return ""
	}
	if e.Path != "" {
		return fmt.Sprintf("%s: %s: %s", e.Code, e.Path, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *ValidationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func validationError(code ErrorCode, path, message string, cause error) error {
	return &ValidationError{Code: code, Path: path, Message: message, Cause: cause}
}
