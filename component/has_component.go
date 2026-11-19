package component

import (
	"slices"
)

func HasComponent[Container ContainerGets](container Container, component Component) bool {

	return slices.Contains(container.Components(), component)

}
