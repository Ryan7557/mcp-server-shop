package jsonrpc

const (
	ErrorParseError     = -32700 // Invalid JSON
	ErrorInvalidRequest = -32600 // Invalid Request object
	ErrorMethodNotFound = -32601 // Method does not exist
	ErrorInvalidParams  = -32602 // Invalid method parameters
	ErrorInternal       = -32603 // Internal JSON-RPC error
)

// NewError creates a new JSON-RPC error
func NewError(code int, message string, data any) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// NewParseError creates a new JSON-RPC parse error
func NewParseError(data any) *Error {
	return NewError(ErrorParseError, "Parse error", data)
}

// NewMethodNotFoundError creates a new JSON-RPC method not found error
func NewMethodNotFoundError(method string) *Error {
	return NewError(ErrorMethodNotFound, "Method not found: "+method, nil)
}

// NewInvalidParamsError creates a new JSON-RPC invalid parameters error
func NewInvalidParamsError(message string) *Error {
	return NewError(ErrorInvalidParams, message, nil)
}

// NewInternalError creates a new JSON-RPC internal error
func NewInternalError(err error) *Error {
	return NewError(ErrorInternal, "Internal error", err.Error())
}
