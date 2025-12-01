package response

import "errors"

var (
	ErrInternalError       = errors.New("something went wrong")
	ErrUnprocessableEntity = errors.New("invalid arguments")
)
