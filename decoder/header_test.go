package decoder

import (
	"testing"

	"github.com/alumigo/container"
)

func TestHeaderCompatibility(t *testing.T) {

	var _ Decoder[func(container.MapGetValue) error] = NewHeader()
}
