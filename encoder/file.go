package encoder

import "strconv"

type FileParameter[Data any] struct {
	Filename string
	Data     Data
	Length   int64
}

type File[Data any] struct {
	Encoder[Data]
}

func NewFile[Data any](
	encoder Encoder[Data],
) *File[Data] {

	result := &File[Data]{
		Encoder: encoder,
	}

	return result
}

func (this *File[Data]) Encode(param Parameter[FileParameter[Data]]) (err error) {

	header := param.Writer.Header()

	if len(param.Data.Filename) > 0 {
		header.Set("Content-Disposition", `attachment; filename="`+param.Data.Filename+`"`)
	}
	if param.Data.Length > 0 {
		header.Set("Content-Length", strconv.FormatInt(param.Data.Length, 10))
	}

	return this.Encoder.Encode(param.WithData(param.Data.Data))
}
