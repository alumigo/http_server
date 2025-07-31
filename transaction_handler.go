package http_server

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"net/http"
)

type TransactionHandler interface {
	Handle(http.ResponseWriter, *http.Request) error
	Response() response.Status
	Request() request.Base
}
