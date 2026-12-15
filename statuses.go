package httpserver

import "net/http"

const (
	StatusOK                    = http.StatusOK
	StatusCreated               = http.StatusCreated
	StatusNoContent             = http.StatusNoContent
	StatusBadRequest            = http.StatusBadRequest
	StatusBadGateway            = http.StatusBadGateway
	StatusUnauthorized          = http.StatusUnauthorized
	StatusForbidden             = http.StatusForbidden
	StatusNotFound              = http.StatusNotFound
	StatusInternalServerError   = http.StatusInternalServerError
	StatusRequestEntityTooLarge = http.StatusRequestEntityTooLarge
)
