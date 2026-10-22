package data

//
//import (
//	"testing"
//
//	"github.com/stretchr/testify/assert"
//)
//
//func TestPath(t *testing.T) {
//
//	testCases := []struct {
//		name       string
//		definition *HttpPath
//		source     *HttpPath
//		expect     map[string]string
//	}{
//		{
//			name:       "colon",
//			definition: NewHttpPathMatcher("/root/dir/:id/:token", []HttpPathMatcher{HttpPathMatcherPrefix(":")}),
//			source:     NewHttpPath("/root/dir/1/xyz"),
//			expect: map[string]string{
//				"id":    "1",
//				"token": "xyz",
//			},
//		},
//		{
//			name:       "braces",
//			definition: NewHttpPathMatcher("/root/dir/{id}/{token}", []HttpPathMatcher{HttpPathMatcherAffix("{", "}")}),
//			source:     NewHttpPath("/root/dir/1/xyz"),
//			expect: map[string]string{
//				"id":    "1",
//				"token": "xyz",
//			},
//		},
//		{
//			name:       "braces",
//			definition: NewHttpPathMatcher("/root/dir/{id}/{token}", []HttpPathMatcher{HttpPathMatcherAffix("{", "}")}),
//			source:     NewHttpPath("/root/dir/1/xyz"),
//			expect: map[string]string{
//				"id":    "1",
//				"token": "xyz",
//			},
//		},
//	}
//
//	for _, tc := range testCases {
//
//		t.Run(tc.name, func(t *testing.T) {
//
//			value, err := tc.definition.Intersect(tc.source)
//			assert.NoError(t, err)
//			assert.Equal(t, tc.expect, value.Get())
//
//		})
//	}
//}
