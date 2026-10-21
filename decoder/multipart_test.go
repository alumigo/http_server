package decoder

import (
	"testing"

	"github.com/alumigo/container"
)

func TestMultipartCompatibility(t *testing.T) {

	var _ Decoder[func(container.MapGetValue) error] = NewMultipart()
}
