package http_server

import (
	"github.com/aeralia/http_server/http_server_request"
	"github.com/aeralia/http_server/http_server_response"
	"net/http"
)

type TransactionHandler interface {
	Handle(http.ResponseWriter, *http.Request) error
	Response() http_server_response.Status
	Request() http_server_request.Base
}
