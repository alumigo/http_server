package component

import (
	"slices"
)

func HasComponent[Container ContainerGet](container Container, component Component) bool {

	return slices.Contains(container.Components(), component)

}
