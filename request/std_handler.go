package request

//
//import (
//	"gogon/http_server/decoder"
//	"net/http"
//)
//
//type StdHandler[StdRequest any] struct {
//	RequestT[StdRequest]
//	acceptable *decoder.Acceptable[StdRequest]
//}
//
//func NewStdHandler[StdRequest any](
//	request RequestT[StdRequest],
//) (result *StdHandler[StdRequest]) {
//	result = &StdHandler[StdRequest]{}
//
//	result.RequestT = request
//	//result.parsers = parsers
//
//	{
//		//containers, ok := any(result.NewBody()).(conversion.Containers)
//		//if ok {
//		//	parsers = append(containers.GetConvertibles(), parsers...)
//		//}
//		//
//		decoders := request.DecodersT()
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
////	return receiver.RequestT.BodyT()
////}
//
//func (receiver *StdHandler[StdRequest]) HandleT(req *http.RequestT) (StdRequest, error) {
//
//	data := receiver.BodyT()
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
//	//	err = validatable.ValidateT()
//	//	if err != nil {
//	//		return data, err
//	//	}
//	//}
//
//	return data, nil
//}
