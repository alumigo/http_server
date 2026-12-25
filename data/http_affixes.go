package data

import (
	"slices"
)

type HttpAffixesResult struct {
	Map    map[string][]any
	Slices []any
}

type HttpAffixes struct {
	affix        [][2]string
	affixRune    [][2]rune
	affixRuneMap map[rune]rune
}

func NewHttpAffixes(affixes ...[2]rune) *HttpAffixes {

	result := &HttpAffixes{
		affixRune:    affixes,
		affixRuneMap: make(map[rune]rune, len(affixes)),
	}

	for _, affix := range affixes {

		result.affix = append(result.affix, [2]string{
			0: string(affix[0]),
			1: string(affix[1]),
		})

		result.affixRuneMap[affix[0]] = affix[1]

	}

	result.affix = slices.Clip(result.affix)
	return result
}

func (this *HttpAffixes) Split(key string) []string {

	var suffix rune
	var posLast int
	var char rune
	var pos int

	results := make([]string, 0, 4)

	for pos, char = range key {

		if suffix != 0 {

			if suffix == char {

				suffix = 0
				result := key[posLast:pos]
				posLast = pos + 1
				results = append(results, result)

			}

			continue
		}

		var ok bool
		suffix, ok = this.affixRuneMap[char]
		if ok {

			if pos == posLast {

				posLast++

			} else {
				result := key[posLast:pos]
				posLast = pos + 1
				results = append(results, result)
			}
		}
	}

	if pos > posLast {
		result := key[posLast:]
		results = append(results, result)
	}

	return results

}
