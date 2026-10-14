package decoder

import (
	"testing"

	"github.com/alumigo/container"
)

func TestQueryCompatibility(t *testing.T) {

	var _ DecoderT[func(container.MapGetValue) error] = NewQueryDefault()
}
