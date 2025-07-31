package http_server

import "github.com/aeralia/http_server/http_server_exchange"

type Server struct {
	handlers     []http_server_exchange.Exchange[any, any]
	errorHandler []http_server_exchange.Error[error]
}

func NewServer(
	transactions []http_server_exchange.Exchange[any, any],
	errorHandler []http_server_exchange.Error[error],
) *Server {

	result := &Server{
		handlers:     transactions,
		errorHandler: errorHandler,
	}

	for _, trx := range transactions {
		result.Append(trx)
	}

	return result
}

func (server *Server) Handlers() []http_server_exchange.Exchange[any, any] {

	return server.handlers
}

func (server *Server) Append(trx http_server_exchange.Exchange[any, any]) {

	//withError := exchange.NewErrorHandler[any, any](trx, server.errorHandler)
	//server.handlers = append(server.handlers, withError)
}

//func (server *Server) Start() {
//
//}
