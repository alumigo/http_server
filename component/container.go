package component

type ContainerGets interface {
	Components() []Component
}

type ContainerGet interface {
	Component() Component
}
