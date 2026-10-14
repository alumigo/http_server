package decoder

import (
	"testing"
)

func TestDecodersTCompatibility(t *testing.T) {

	var _ DecoderT[string] = DecodersT[string]{}
}
