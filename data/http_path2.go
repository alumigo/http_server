package data

//
//import (
//	"strings"
//
//	"github.com/alumigo/container"
//)
//
//type HttpPathMatcher func(string) (string, bool)
//
//type HttpPath struct {
//	*container.Map[int, string]
//}
//
//func NewHttpPath(path string) *HttpPath {
//
//	paths := strings.Split(path, "/")
//	if paths[0] == "" {
//		paths = paths[1:]
//	}
//
//	containers := container.NewMap[int, string](nil)
//	for i, v := range paths {
//		_ = containers.SetItem(i, v)
//	}
//
//	return &HttpPath{
//		Map: containers,
//	}
//}
//
//func NewHttpPathMatcher(path string, matchers []HttpPathMatcher) *HttpPath {
//
//	paths := NewHttpPath(path)
//
//	for i, value := range paths.Iterate {
//
//		_ = paths.DeleteItem(i)
//
//		for _, matcher := range matchers {
//			matched, ok := matcher(value)
//			if ok {
//				_ = paths.SetItem(i, matched)
//				break
//			}
//		}
//	}
//
//	return paths
//}
//
//func (h *HttpPath) Intersect(source container.MapGet[int, string]) (*container.Map[string, string], error) {
//
//	containers := container.NewMap[string, string](nil)
//
//	for i, path := range h.Iterate {
//
//		data, ok, err := source.GetItem(i)
//		if err != nil {
//			return nil, err
//		}
//		if ok {
//			_ = containers.SetItem(path, data)
//		}
//	}
//	return containers, nil
//}
