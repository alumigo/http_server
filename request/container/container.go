package http_server_request_container

// RequestGetter is a generic interface combining RequestSetter and Accessor for managing requests of type Req.
type RequestContainer[Req any] interface {
	RequestSetter[Req]
	RequestGetter[Req]
}

// RequestSetter is a generic interface for mutating and setting a Request of a specified type Req.
type RequestSetter[Req any] interface {
	SetRequest(Req)
}

// Accessor is a generic interface for accessing a Request of a specified type Req.
type RequestGetter[Req any] interface {
	Request() Req
}
