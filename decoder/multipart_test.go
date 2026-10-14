package decoder

import (
	"testing"

	"github.com/alumigo/container"
)

func TestMultipartCompatibility(t *testing.T) {

	var _ DecoderT[func(container.MapGetValue) error] = NewMultipart()
}
