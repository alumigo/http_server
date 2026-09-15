package data

import (
	"slices"
)

type HttpAffixesResult struct {
	Map    map[string][]any
	Slices []any
}

type HttpAffixes struct {
	affix [][2]string
}

func NewHttpAffixes(affixes [][2]rune) *HttpAffixes {

	result := &HttpAffixes{}

	for _, affix := range affixes {

		result.affix = append(result.affix, [2]string{
			0: string(affix[0]),
			1: string(affix[1]),
		})
	}

	result.affix = slices.Clip(result.affix)
	return result
}

func (this *HttpAffixes) Match(key string, sources map[string][]any) HttpAffixesResult {

	// search equal
	for k, child := range sources {

		if key == k {
			return HttpAffixesResult{
				Slices: child,
			}
		}
	}

	result := make(map[string][]any, len(sources))

	for k, child := range sources {

		for _, pairs := range this.affix {

			current, next := this.Prefix(k, pairs)

			if key != current {
				continue
			}

			if len(next) == 0 {
				return HttpAffixesResult{
					Slices: child,
				}
			}

			result[next] = child
			break

		}
	}

	if len(result) == 0 {
		return HttpAffixesResult{}
	}

	return HttpAffixesResult{
		Map: result,
	}
}

func (this *HttpAffixes) Prefix(key string, pairs [2]string) (string, string) {

	//preKey := key
	prePosition := 0
	postPosition := len(key)

	// remove prefix from key
	if key[0:1] == pairs[0] {

		prePosition = 1
	}

	key = key[prePosition:]

	pos, ok := this.Indexes(key, pairs)
	if ok {
		postPosition = pos
	}

	// zero length pre key
	if postPosition == 0 {
		return "", key[prePosition:]
	}

	//if len(key) > 0 {
	//	if key[prePosition:postPosition] != targetKey {
	//		return "", "", false
	//	}
	//}

	preKey := key[0:postPosition]
	postKey := key[postPosition:]

	if len(postKey) > 0 && string(postKey[0]) == pairs[1] {
		postKey = postKey[1:]
	}

	return preKey, postKey
}

func (this *HttpAffixes) Indexes(haystack string, needles [2]string) (int, bool) {

	prefix := needles[0][0]
	suffix := needles[1][0]
	length := len(haystack)

	for i := 0; i < length; i++ {

		switch haystack[i] {
		case prefix:
			return i, true
		case suffix:
			return i, true
		}
	}

	return 0, false

}

func (this *HttpAffixes) Prefixes(sources map[string][]any) []string {

	unique := make(map[string]struct{}, len(sources))
	result := make([]string, 0, len(sources))

	for k := range sources {

		for _, pairs := range this.affix {

			preKey := k
			// remove prefix from key
			if preKey[0:1] == pairs[0] {

				preKey = preKey[1:]
			}

			pos, ok := this.Indexes(preKey, pairs)
			if ok {
				preKey = preKey[0:pos]
			}

			_, ok = unique[preKey]
			if !ok {
				unique[preKey] = struct{}{}
				result = append(result, preKey)
			}
			break
		}
	}

	return result
}
