package decoders

import "github.com/aeralia/http_server/decoder"

type Decoders[Target any] []decoder.Decoder[Target]
