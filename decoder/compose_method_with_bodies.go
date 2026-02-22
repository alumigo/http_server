package decoder

//
//var composeMethodWithBodiesDefault = []string{
//	"POST", "PUT", "PATCH", "DELETE",
//}
//
//type ComposeMethodWithBodies struct {
//	methods []string
//}
//
//func NewComposeMethodWithBodiesDefault() *ComposeMethodWithBodies {
//
//	return NewComposeMethodWithBodies(composeMethodWithBodiesDefault)
//}
//
//func NewComposeMethodWithBodies(methods []string) *ComposeMethodWithBodies {
//
//	return &ComposeMethodWithBodies{
//		methods: methods,
//	}
//
//}
//
//func (receiver *ComposeMethodWithBodies) Initialize(req Request) bool {
//
//	for _, method := range receiver.methods {
//
//		if method == req.Method() {
//			return true
//		}
//
//		if method == req.Method() {
//			return true
//		}
//	}
//
//	return false
//
//}
