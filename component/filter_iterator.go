package component

import (
	"iter"
	"slices"
)

func FilterIterator[Type ContainerGet](encoder iter.Seq[Type], component Component) []Type {

	var result []Type

	for e := range encoder {

		if slices.Contains(e.Components(), component) {

			result = append(result, e)
		}
	}

	return result

}
