package decoder

import (
	"testing"

	"github.com/alumigo/container"
)

func TestHeaderCompatibility(t *testing.T) {

	var _ DecoderT[func(container.MapGetValue) error] = NewHeader()
}
