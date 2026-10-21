package decoder

import (
	"testing"
)

func TestJsonNativeCompatibility(t *testing.T) {

	var _ Decoder[string] = NewJsonNative[string]()
}
