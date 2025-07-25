package result

import (
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
	"sort"
	"strconv"
	"strings"
)

func FormToMap(
	prefixes []rune,
	suffixes []rune,
	value map[string][]any,
) any {

	seps := arrutil.CombineToMap(prefixes, make([]struct{}, 0, len(prefixes)))

	v := NewFormToMapContainer(len(value))

	for key, val := range value {

		keys := strings.FieldsFunc(key, func(r rune) (ok bool) {
			_, ok = seps[r]
			return ok
		})

		for i, k := range keys {

			keys[i] = strings.TrimRight(k, string(suffixes))
		}

		v.Add(keys, val)
	}

	return v.Pack()

}

type FormToMapContainer struct {
	children  map[string]*FormToMapContainer
	sliceKey  []lo.Entry[int, string]
	value     []any
	sliceMode bool
	capacity  int
}

func NewFormToMapContainer(capacity int) *FormToMapContainer {

	return &FormToMapContainer{
		children:  make(map[string]*FormToMapContainer, capacity),
		sliceKey:  make([]lo.Entry[int, string], 0, capacity),
		capacity:  capacity,
		sliceMode: true,
	}
}

func (receiver *FormToMapContainer) IsValue() bool {

	return len(receiver.value) > 0
}
func (receiver *FormToMapContainer) Value() []any {

	return receiver.value
}

func (receiver *FormToMapContainer) Add(keys []string, v []any) {

	length := len(keys)

	if length == 0 {
		receiver.value = v
		return
	}

	key := keys[0]
	if key == "" {
		key = "0"
	}

	if receiver.sliceMode {

		num, err := strconv.ParseInt(key, 10, 32)

		if err != nil {

			receiver.sliceMode = false
			receiver.sliceKey = nil

		} else {

			receiver.sliceKey = append(receiver.sliceKey, lo.Entry[int, string]{
				Key:   int(num),
				Value: key,
			})

			sort.SliceStable(receiver.sliceKey, func(i, j int) bool {
				return receiver.sliceKey[i].Key < receiver.sliceKey[j].Key
			})
		}
	}

	value, ok := receiver.children[key]

	if !ok {
		value = NewFormToMapContainer(receiver.capacity)
		receiver.children[key] = value
	}

	var next []string
	if len(keys) > 1 {
		next = keys[1:]
	}

	value.Add(next, v)
}

func (receiver *FormToMapContainer) Pack() any {

	if len(receiver.children) == 0 {
		return receiver.value
	}

	if receiver.sliceMode {

		var values []any

		//for _, value := range receiver.children {
		for _, key := range receiver.sliceKey {

			value, _ := receiver.children[key.Value]

			data := value.Pack()

			if value.IsValue() {

				values = append(values, value.Value()...)

			} else {

				values = append(values, data)
			}

		}
		return values
	}

	values := make(map[string]any)

	for key, value := range receiver.children {
		data := value.Pack()
		values[key] = data
	}
	return values

}
