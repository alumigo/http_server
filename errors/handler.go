package errors

import (
	"fmt"
)

type Handler struct {
	Handler error
	Origin  error
}

func NewHandler(handler error, origin error) error {

	result := &Handler{
		Handler: handler,
		Origin:  origin,
	}
	return result
}

func (e *Handler) Error() string {

	return fmt.Sprintf(
		"Error handler failed: handler error %s, origin error %s.",
		e.Handler.Error(),
		e.Origin.Error(),
	)
}
