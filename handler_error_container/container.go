package handler_error_container

//
//// Container represents a generic interface that combines mutator, accessor, and handler functionalities.
//// It enables setting, retrieving, and handling operations for a given request and response type.
//type Container[Req error, Res any] interface {
//	Mutator[Req, Res]
//	Accessor[Req, Res]
//	Value[Req, Res]
//}
//
//// Mutator is an interface defining a contract to set a handler for processing requests and responses.
//type Mutator[Req error, Res any] interface {
//	SetHandler(handler.Value[Req, Res])
//}
//
//// Accessor is a generic interface that provides a method to retrieve a handler for processing requests and responses.
//type Accessor[Req error, Res any] interface {
//	Value() handler.Value[Req, Res]
//}
//
//// Value represents a generic interface for handling requests and producing responses with possible errors.
//type Value[Req error, Res any] interface {
//	Handle(context.Context, Req, Res) (Res, error)
//}
//
//// HandlerErrorContainer is a type alias for Container, combining Mutator, Accessor, and Value interfaces.
//type HandlerErrorContainer[Req error, Res any] = Container[Req, Res]
//
//// HandlerErrorMutator is a type alias for Mutator, representing an interface to set a handler with request and response types.
//type HandlerErrorMutator[Req error, Res any] = Mutator[Req, Res]
//
//// HandlerErrorAccessor is a type alias for Accessor, parameterized by request and response types.
//type HandlerErrorAccessor[Req error, Res any] = Accessor[Req, Res]
//
//// HandlerErrorHandler is a type alias for Value, defining a generic interface to handle requests and responses.
//type HandlerErrorHandler[Req error, Res any] = Value[Req, Res]
