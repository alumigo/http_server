package server

import (
	"fmt"
	"strings"

	"github.com/alumigo/http_server/transaction"
)

func Log(callback func(...any), transactions []transaction.TransactionAny) {

	for _, t := range transactions {
		LogTransaction(callback, t)
	}
}

func LogTransaction(callback func(...any), transaction transaction.TransactionAny) {

	req := transaction.RequestAny()
	res := transaction.ResponseAny()

	var results []string

	results = append(results, fmt.Sprintf("Route Registered: %s %s", req.Method(), req.Path()))
	results = append(results, fmt.Sprintf("\treq: %T", req.BodyAny()))

	messageResponse := fmt.Sprintf("%d %T", res.Status(), res.BodyAny())

	results = append(results, messageResponse)

	//if i, ok := transaction.(info.Info); ok {
	//	results = append(results, fmt.Sprintf("\tsum: %s", i.Summary()))
	//	results = append(results, fmt.Sprintf("\ttag: %s", strings.Join(i.Tags(), ", ")))
	//	results = append(results, fmt.Sprintf("\tdsc: %s", i.Description()))
	//}

	callback(strings.Join(results, "\r\n"))
}
