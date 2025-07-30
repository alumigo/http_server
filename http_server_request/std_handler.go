package http_server_request

//
//import (
//	"gogon/http_server/decoder"
//	"net/http"
//)
//
//type StdHandler[Req any] struct {
//	Request[Req]
//	acceptable *decoder.Acceptable[Req]
//}
//
//func NewStdHandler[Req any](
//	request Request[Req],
//) (result *StdHandler[Req]) {
//	result = &StdHandler[Req]{}
//
//	result.Request = request
//	//result.parsers = parsers
//
//	{
//		//containers, ok := any(result.NewBody()).(conversion.Containers)
//		//if ok {
//		//	parsers = append(containers.Convertibles(), parsers...)
//		//}
//		//
//		decoders := request.Decoders()
//		//for _, value := range decoders {
//		//	withParser, ok := value.(decoder.WithParser)
//		//if ok {
//		//	withParser.AddParser(parsers)
//		//}
//		//}
//
//		result.acceptable = decoder.NewAcceptable[Req](decoders)
//	}
//
//	return
//}
//
////func (receiver *StdHandler[Req]) NewBody() Req {
////
////	return receiver.Request.Body()
////}
//
//func (receiver *StdHandler[Req]) Handle(req *http.Request) (Req, error) {
//
//	data := receiver.Body()
//
//	decoders, err := receiver.acceptable.decoders(req)
//	if err != nil {
//		return data, err
//	}
//
//	data, err = decoder.Decodes(decoders, req, data)
//	if err != nil {
//		return data, err
//	}
//
//	//if validatable, ok := any(data).(data.Validatable); ok {
//	//	err = validatable.Validate()
//	//	if err != nil {
//	//		return data, err
//	//	}
//	//}
//
//	return data, nil
//}
