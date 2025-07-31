package http_server

import "github.com/aeralia/http_server/exchange"

type Server struct {
	handlers     []exchange.Exchange[any, any]
	errorHandler []exchange.Error[error]
}

func NewServer(
	transactions []exchange.Exchange[any, any],
	errorHandler []exchange.Error[error],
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

func (server *Server) Handlers() []exchange.Exchange[any, any] {

	return server.handlers
}

func (server *Server) Append(trx exchange.Exchange[any, any]) {

	//withError := exchange.NewErrorHandler[any, any](trx, server.errorHandler)
	//server.handlers = append(server.handlers, withError)
}

//func (server *Server) Start() {
//
//}
