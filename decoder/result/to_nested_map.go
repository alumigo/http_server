package result

//
//import (
//	"github.com/gookit/goutil/arrutil"
//	"sort"
//	"strconv"
//	"strings"
//)
//
//type UrlValueContainer struct {
//	Key  string
//	Keys []string
//}
//
//func ToNestedMap(
//	//prefix string,
//	//suffix string,
//	value map[string]any,
//	separators []rune,
//) any {
//
//	seps := arrutil.CombineToMap(separators, make([]struct{}, len(separators)))
//
//	container := make(map[string]any, len(value))
//
//	for key, val := range value {
//
//		keys := strings.FieldsFunc(key, func(r rune) (ok bool) {
//			_, ok = seps[r]
//			return ok
//		})
//		for i, k := range keys {
//			keys[i] = k
//		}
//
//		container = ToNestedMapWrapMap(container, keys, val)
//	}
//
//	return ToNestedMapCombineArray(container)
//
//}
//
//func ToNestedMapCombineArray(resources map[string]any) any {
//
//	type Number struct {
//		number int
//		value  any
//	}
//
//	numbers := make([]Number, 0, len(resources))
//
//	for i, value := range resources {
//
//		maps, isMap := value.(map[string]any)
//		if isMap {
//			resources[i] = ToNestedMapCombineArray(maps)
//		}
//
//		num, err := strconv.ParseInt(i, 10, 32)
//
//		if err != nil {
//
//			return resources
//
//		} else {
//
//			numbers = append(numbers, Number{
//				number: int(num),
//				value:  value,
//			})
//		}
//	}
//
//	sort.SliceStable(numbers, func(i, j int) bool {
//		return numbers[i].number < numbers[j].number
//	})
//
//	slices := make([]any, 0, len(resources))
//	for _, number := range numbers {
//
//		s, ok := number.value.([]any)
//		if ok {
//			slices = append(slices, s...)
//		} else {
//			slices = append(slices, number.value)
//		}
//	}
//
//	return slices
//}
//
//func ToNestedMapWrapMap(resources map[string]any, keys []string, value any) map[string]any {
//
//	if len(keys) == 1 {
//		resources[keys[0]] = value
//		return resources
//	}
//
//	var container map[string]any
//
//	val, exist := resources[keys[0]]
//	if exist {
//
//		maps, ok := val.(map[string]any)
//		if ok {
//			container = maps
//		} else {
//			// TODO ERROR
//			panic("ABCD")
//		}
//
//	} else {
//		container = make(map[string]any)
//	}
//
//	resources[keys[0]] = ToNestedMapWrapMap(
//		container,
//		keys[1:],
//		value,
//	)
//
//	return resources
//}
