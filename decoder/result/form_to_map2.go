package result

import (
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
	"sort"
	"strings"
)

var Num = []byte("0123456789")

type FormToMap2Container struct {
	Keys  []string
	Value map[string]FormToMap2Container
}

func FormToMap2(
	prefixes []rune,
	suffixes []rune,
	value map[string][]any,
) any {

	seps := arrutil.CombineToMap(prefixes, make([]struct{}, 0, len(prefixes)))
	containers := NewFormToMapContainer2(len(value))

	for key, val := range value {

		keys := strings.FieldsFunc(key, func(r rune) (ok bool) {
			_, ok = seps[r]
			return ok
		})

		for i, k := range keys {

			keys[i] = strings.TrimRight(k, string(suffixes))
		}

		containers.Add(keys, val)
	}

	return containers.Pack()

}

//func FormToMapToNested(
//	containers []FormToMap2Container,
//) any {
//
//	keys := make([]uint8, 0, 32)
//
//	for _, container := range containers {
//
//		if len(container.Keys) > 0 {
//			keys = append(keys, []uint8(container.Keys[0])...)
//		}
//
//		lo.Every(Num, []uint8(container.Keys[0]))
//	}
//}

type FormToMapContainer2 struct {
	children map[string]*FormToMapContainer2
	value    []any
	//keys     []uint8
	capacity int
}

func NewFormToMapContainer2(capacity int) *FormToMapContainer2 {

	return &FormToMapContainer2{
		children: make(map[string]*FormToMapContainer2, capacity),
		//sliceKey:  make([]lo.Entry[int, string], 0, capacity),
		capacity: capacity,
		//sliceMode: true,
	}
}

func (receiver *FormToMapContainer2) Add(keys []string, v []any) {

	length := len(keys)

	if length == 0 {
		receiver.value = v
		return
	}

	key := keys[0]
	if key == "" {
		key = "0"
	}

	value, ok := receiver.children[key]

	if !ok {
		value = NewFormToMapContainer2(receiver.capacity)
		receiver.children[key] = value
	}

	var next []string
	if len(keys) > 1 {
		next = keys[1:]
	}

	value.Add(next, v)

}

func (receiver *FormToMapContainer2) IsValue() bool {

	return len(receiver.value) > 0
}
func (receiver *FormToMapContainer2) Value() []any {

	return receiver.value
}

func (receiver *FormToMapContainer2) Pack() any {

	if len(receiver.children) == 0 {
		return receiver.value
	}

	keys := make([]byte, 0, 64)
	for k := range receiver.children {
		keys = append(keys, []byte(k)...)
	}

	sliceMode := lo.Every(Num, keys)

	if sliceMode {
		return receiver.PackArray()
	}

	return receiver.PackMap()
}

func (receiver *FormToMapContainer2) PackMap() map[string]any {

	values := make(map[string]any, len(receiver.children))

	for key, value := range receiver.children {
		values[key] = value.Pack()
	}
	return values
}

func (receiver *FormToMapContainer2) PackArray() []any {

	buffer := make([]lo.Entry[string, *FormToMapContainer2], 0, len(receiver.children))

	for k, v := range receiver.children {

		buffer = append(buffer, lo.Entry[string, *FormToMapContainer2]{
			Value: v,
			Key:   k,
		})
	}

	sort.SliceStable(buffer, func(i, j int) bool {
		return buffer[i].Key < buffer[j].Key
	})

	result := make([]any, 0, len(receiver.children))
	for _, v := range buffer {

		if v.Value.IsValue() {
			result = append(result, v.Value.Value()...)
		} else {
			result = append(result, v.Value.Pack())
		}
	}

	return result
}
