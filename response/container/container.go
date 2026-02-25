package container

// ResponseGetter is a generic interface combining ResponseSetter and Accessor for managing responses of type TransformerSchema.
type ResponseContainer[Res any] interface {
	ResponseSetter[Res]
	ResponseGetter[Res]
}

// ResponseSetter is a generic interface for mutating and setting a ResponseT of a specified type TransformerSchema.
type ResponseSetter[Res any] interface {
	SetResponseT(Res)
}

// Accessor is a generic interface for accessing a Response of a specified type TransformerSchema.
type ResponseGetter[Res any] interface {
	ResponseT() Res
}
