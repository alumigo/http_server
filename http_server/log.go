package http_server

import (
	"fmt"
	"github.com/aeralia/http_server/http_server_exchange"
	"strings"
)

func Log(callback func(...any), transactions []http_server_exchange.Exchange[any, any]) {

	for _, t := range transactions {
		LogTransaction(callback, t)
	}
}

func LogTransaction(callback func(...any), transaction http_server_exchange.Exchange[any, any]) {

	req := transaction.Request()
	res := transaction.Response()

	var results []string

	results = append(results, fmt.Sprintf("Route Registered: %s %s", req.Method(), req.Path()))
	results = append(results, fmt.Sprintf("\treq: %T", req.Body()))

	messageResponse := fmt.Sprintf("%d %T", res.Status(), res.Body())

	results = append(results, messageResponse)

	//if i, ok := transaction.(info.Info); ok {
	//	results = append(results, fmt.Sprintf("\tsum: %s", i.Summary()))
	//	results = append(results, fmt.Sprintf("\ttag: %s", strings.Join(i.Tags(), ", ")))
	//	results = append(results, fmt.Sprintf("\tdsc: %s", i.Description()))
	//}

	callback(strings.Join(results, "\r\n"))
}
