package result

//func FormToMap(data map[string][]any) any {
//
//}

type HttpValueAccessor struct {
	prefix string
	suffix string
	data   map[string][]string
	cache  map[string][]string
}

func NewHttpValueAccessor(
	prefix string,
	suffix string,
	data map[string][]string,
) *HttpValueAccessor {

	return &HttpValueAccessor{
		prefix: prefix,
		suffix: suffix,
		data:   data,
		cache:  make(map[string][]string, len(data)),
	}

}

func (this *HttpValueAccessor) DirectGet(key string) (result []string, ok bool) {

	result, ok = this.data[key]

	return
}

//func (this *HttpValueAccessor) PrefixGet(key string) (result []string, ok bool) {
//
//	for k, value := range this.data {
//
//		strings.HasPrefix(k, key)
//
//	}
//
//	return
//}

//func (this *HttpValueAccessor) Get(keys ...string) []string {
//
//	for i, key := range keys {
//
//		if i == 0 {
//			continue
//		}
//
//		keys[i] = this.prefix + key + this.suffix
//	}
//
//	path := strings.Join(keys, "")
//
//	value, ok := this.data[path]
//
//	if ok {
//		this.cache[path] = value
//		return value
//	}
//
//
//}
