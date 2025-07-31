package http_server_header

type HeaderSetter[Data any] interface {
	SetHeader(Data)
}

type HeaderGetter[Data any] interface {
	Header() Data
}

type HeaderContainer[Data any] interface {
	HeaderSetter[Data]
	HeaderGetter[Data]
}

type HeaderSetterError[Data any] interface {
	SetHeader(Data)
}

type HeaderContainerError[Data any] interface {
	HeaderSetterError[Data]
	HeaderGetter[Data]
}
