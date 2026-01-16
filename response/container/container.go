package container

// ResponseGetter is a generic interface combining ResponseSetter and Accessor for managing responses of type Res.
type ResponseContainer[Res any] interface {
	ResponseSetter[Res]
	ResponseGetter[Res]
}

// ResponseSetter is a generic interface for mutating and setting a ResponseT of a specified type Res.
type ResponseSetter[Res any] interface {
	SetResponseT(Res)
}

// Accessor is a generic interface for accessing a Response of a specified type Res.
type ResponseGetter[Res any] interface {
	ResponseT() Res
}
