package http_server

//
//import "github.com/aeralia/http_server/transaction"
//
//type Server struct {
//	handlers     []transaction.Exchange[any, any]
//	errorHandler []transaction.Error[error]
//}
//
//func NewServer(
//	transactions []transaction.Exchange[any, any],
//	errorHandler []transaction.Error[error],
//) *Server {
//
//	result := &Server{
//		handlers:     transactions,
//		errorHandler: errorHandler,
//	}
//
//	for _, trx := range transactions {
//		result.Append(trx)
//	}
//
//	return result
//}
//
//func (server *Server) Handlers() []transaction.Exchange[any, any] {
//
//	return server.handlers
//}
//
//func (server *Server) Append(trx transaction.Exchange[any, any]) {
//
//	//withError := exchange.NewErrorHandler[any, any](trx, server.errorHandler)
//	//server.handlers = append(server.handlers, withError)
//}

//func (server *Server) Start() {
//
//}
