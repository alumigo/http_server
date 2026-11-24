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

	header := param.ResponseWriter.Header()

	if len(param.Response.Filename) > 0 {
		header.Set("Content-Disposition", `attachment; filename="`+param.Response.Filename+`"`)
	}
	if param.Response.Length > 0 {
		header.Set("Content-Length", strconv.FormatInt(param.Response.Length, 10))
	}

	return this.Encoder.Encode(param.WithData(param.Response.Data))
}
