package decoder

import (
	"testing"
)

func TestDecodersCompatibility(t *testing.T) {

	var _ DecoderAny = DecodersAny{}
}
