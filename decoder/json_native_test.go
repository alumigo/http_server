package decoder

import (
	"testing"
)

func TestJsonNativeCompatibility(t *testing.T) {

	var _ DecoderT[string] = NewJsonNative[string]()
}
