package request

//
//import (
//	"gogon/http_server/decoder"
//	"net/http"
//)
//
//type StdHandler[StdRequest any] struct {
//	Request[StdRequest]
//	acceptable *decoder.Acceptable[StdRequest]
//}
//
//func NewStdHandler[StdRequest any](
//	request Request[StdRequest],
//) (result *StdHandler[StdRequest]) {
//	result = &StdHandler[StdRequest]{}
//
//	result.Request = request
//	//result.parsers = parsers
//
//	{
//		//containers, ok := any(result.NewBody()).(conversion.Containers)
//		//if ok {
//		//	parsers = append(containers.GetConvertibles(), parsers...)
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
//		result.acceptable = decoder.NewAcceptable[StdRequest](decoders)
//	}
//
//	return
//}
//
////func (receiver *StdHandler[StdRequest]) NewBody() StdRequest {
////
////	return receiver.Request.Body()
////}
//
//func (receiver *StdHandler[StdRequest]) Handle(req *http.Request) (StdRequest, error) {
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
