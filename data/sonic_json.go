package data

import (
	"github.com/alumigo/container"
	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/ast"
)

type Json struct {
	json     *ast.Node
	errorLog func(error)
}

func NewJsonFromValueDefault(
	value any,
) (*Json, error) {

	return NewJsonFromValue(value,
		ast.SearchOptions{
			ValidateJSON:   false,
			ConcurrentRead: false,
		},
		// no operation error log
		// it is just input error, treat as empty assignment
		func(error) {})
}

func NewJsonFromValue(
	value any,
	option ast.SearchOptions,
	errorLog func(error),
) (*Json, error) {

	bytes, err := sonic.Marshal(value)
	if err != nil {
		return nil, err
	}

	return NewJson(bytes, option, errorLog)
}

func NewJson(
	json []byte,
	option ast.SearchOptions,
	errorLog func(error),
) (*Json, error) {

	result, err := sonic.GetWithOptions(json, option)
	if err != nil {
		return nil, err
	}
	return NewJsonSonic(&result, errorLog), nil

}
func NewJsonDefault(
	json []byte,
) (*Json, error) {

	return NewJson(json,
		ast.SearchOptions{
			ValidateJSON:   false,
			ConcurrentRead: false,
		},
		// no operation error log
		// it is just input error, treat as empty assignment
		func(error) {},
	)

}

func NewJsonSonic(
	json *ast.Node,
	errorLog func(error),
) *Json {

	return &Json{
		json:     json,
		errorLog: errorLog,
	}
}

func (this *Json) GetItemAny(key any) (any, bool, error) {

	return this.GetItem(key)
}

func (this *Json) GetItem(key any) (container.GetAny, bool, error) {

	next := this.json.GetByPath(key)

	if next.Exists() {

		return NewJsonSonic(next, this.errorLog), true, nil
	}

	return nil, false, nil
}

func (this *Json) Iterate(yield func(any, container.GetAny) bool) {

	switch this.json.TypeSafe() {
	case 5, 6:
	default:
		return
	}

	err := this.json.ForEach(func(seq ast.Sequence, v *ast.Node) bool {

		if seq.Key != nil {
			return yield(*seq.Key, NewJsonSonic(v, this.errorLog))
		}

		return yield(seq.Index, NewJsonSonic(v, this.errorLog))

	})

	if err != nil {
		this.errorLog(err)
	}

}

func (this *Json) IterateAny(yield func(any, any) bool) {

	this.Iterate(func(a any, getAny container.GetAny) bool {
		return yield(a, getAny)
	})

}

func (this *Json) GetAny() any {

	val, err := this.json.Interface()

	if err != nil {
		this.errorLog(err)
		return nil
	}

	return val
}

func (this *Json) Valid() bool {

	return this.json.Exists()
}

func (this *Json) IsEmpty() bool {

	return !this.json.Exists()
}
