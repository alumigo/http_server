package http_server

//
//import (
//	"bytes"
//	"context"
//	"encoding/json"
//	"fmt"
//	"github.com/go-chi/chi/v5"
//	"github.com/go-chi/chi/v5/middleware"
//	"github.com/stretchr/testify/assert"
//	"github.com/swaggest/openapi-go/openapi31"
//	"gogon/body/decoder"
//	"gogon/body/encoder"
//	"gogon/reflector"
//	errorHandler "gogon/server/error_handler"
//	"gogon/transaction"
//	"gogon/transaction/body"
//	"gogon/transaction/request"
//	"gogon/transaction/response"
//	"gogon/transaction/response/definition"
//	"gogon/validator/openapi"
//	chi2 "gogon/wrapper/chi"
//	"io"
//	"mime/multipart"
//	"net/http"
//	"net/http/httptest"
//	"net/url"
//	"strings"
//	"testing"
//)
//
//func createServer() (*Server, *chi.Mux) {
//
//	Router := chi.NewRouter()
//	Router.Use(middleware.Logger)
//
//	Reflector := &openapi31.Reflector{}
//	Reflector.Spec = &openapi31.Spec{Openapi: "3.0.3"}
//	Reflector.Spec.Info.
//		WithTitle("Things API").
//		WithVersion("1.2.3").
//		WithDescription("Put something here")
//
//	decoders := decoder.decoders{
//		decoder.NewJson(),
//		decoder.NewUrlEncoded(),
//		decoder.NewHeaderDefault(),
//		decoder.NewMultipart(),
//		decoder.NewMultipartFileDefault(),
//		decoder.NewQueryDefault(),
//		decoder.NewPathDefault(chi2.PathExtractor),
//	}
//
//	EncodersT := []encoder.optionFn{
//		encoder.NewJson(),
//		&encoder.String{},
//	}
//
//	Log := *NewLog(func(args ...any) {
//		fmt.Println(args...)
//	})
//	ErrorHandler := errorHandler.ErrorHandlers{
//		errorHandler.Validation,
//		errorHandler.Generic,
//	}
//
//	var validators openapi.fields
//	validators = openapi.fields{
//		openapi.Minimum(),
//		openapi.Maximum(),
//		openapi.StringLengthMaximum(),
//		openapi.StringLengthMinimum(),
//		openapi.Constant(nil),
//		openapi.Enum(nil),
//		openapi.Regex(),
//		openapi.SlicesLengthMinimum(),
//		openapi.SlicesLengthMaximum(),
//	}
//
//	server := NewServer(
//		&reflector.Openapi31{
//			Reflector: Reflector,
//		},
//		Router,
//		decoders,
//		EncodersT,
//		Log,
//		ErrorHandler.HandleT,
//		validators,
//	)
//
//	return server, Router
//}
//
//func TestServerSimpleDataStruct(t *testing.T) {
//
//	type SimpleReq struct {
//		data        string `json:"title" form:"title"`
//		Query       string `query:"name"`
//		Path        string `path:"path"`
//		ContentType string `header:"content-type"`
//	}
//
//	type SimpleRes struct {
//		data        string `json:"title"`
//		Query       string `json:"name"`
//		Path        string `json:"path"`
//		ContentType string `json:"contentType"`
//	}
//
//	Tests := []struct {
//		name          string
//		requestBody   func() (io.Reader, string)
//		requestPath   string
//		requestQuery  func() string
//		responseError map[string]any
//		status        int
//		controller    transaction.TransactionT[SimpleReq, SimpleRes]
//		responseBody  *SimpleRes
//	}{
//		{
//			name:        "multipart form data",
//			status:      201,
//			requestPath: "/path/file",
//			requestQuery: func() string {
//				value := url.Values{}
//				value.Set("name", "steve")
//				return value.EncodeT()
//			},
//			requestBody: func() (io.Reader, string) {
//
//				bodyRequest := new(bytes.Buffer)
//				writer := multipart.NewWriter(bodyRequest)
//
//				writer.WriteField("title", "title")
//
//				assert.NoError(t, writer.Close())
//				return bodyRequest, writer.FormDataContentType()
//			},
//			responseBody: &SimpleRes{
//				data:        "title",
//				ContentType: "multipart/form-data; boundary",
//				Query:       "steve",
//				Path:        "file",
//			},
//			controller: &transaction.Standard[SimpleReq, SimpleRes]{
//				Tags:        []string{"example full"},
//				Description: "full",
//				Summary:     "full",
//				RequestT:     request.NewStructParseTagX[SimpleReq](http.MethodPut, "/path/{path}", body.NewStruct[SimpleReq]()),
//				ResponseT: &response.Struct[SimpleReq, SimpleRes]{
//					Bindable: definition.NewStructParseTagX[SimpleRes](201, body.NewStruct[SimpleRes]()),
//
//					HandleT: func(ctx context.Context, req SimpleReq) (SimpleRes, error) {
//						res := SimpleRes{
//							data:        req.data,
//							Query:       req.Query,
//							Path:        req.Path,
//							ContentType: strings.Split(req.ContentType, "=")[0],
//						}
//
//						return res, nil
//					},
//					Messages: []error{
//						&url.Error{},
//						&http.FullError{},
//					},
//				},
//			},
//		},
//		{
//			name:        "json",
//			status:      201,
//			requestPath: "/path/file",
//			requestBody: func() (io.Reader, string) {
//
//				requestBody := &SimpleReq{
//					data: "title",
//				}
//				data, err := json.Assign(requestBody)
//				assert.NoError(t, err)
//				return strings.NewReader(string(data)), "application/json"
//			},
//			responseBody: &SimpleRes{
//				data:        "title",
//				ContentType: "application/json",
//				Path:        "file",
//			},
//			controller: &transaction.Standard[SimpleReq, SimpleRes]{
//				Tags:        []string{"example full"},
//				Description: "full",
//				Summary:     "full",
//				RequestT:     request.NewStructParseTagX[SimpleReq](http.MethodPut, "/path/{path}", body.NewStruct[SimpleReq]()),
//				ResponseT: &response.Struct[SimpleReq, SimpleRes]{
//					Bindable: definition.NewStructParseTagX[SimpleRes](201, body.NewStruct[SimpleRes]()),
//
//					HandleT: func(ctx context.Context, req SimpleReq) (SimpleRes, error) {
//						res := SimpleRes{
//							data:        req.data,
//							Query:       req.Query,
//							Path:        req.Path,
//							ContentType: req.ContentType,
//						}
//
//						return res, nil
//					},
//					Messages: []error{
//						&url.Error{},
//						&http.FullError{},
//					},
//				},
//			},
//		},
//		{
//			name:        "url encoded",
//			status:      201,
//			requestPath: "/path/file",
//			requestBody: func() (io.Reader, string) {
//
//				data := url.Values{}
//				data.Set("title", "title")
//
//				return strings.NewReader(data.EncodeT()), "application/x-www-form-urlencoded"
//			},
//			responseBody: &SimpleRes{
//				data:        "title",
//				ContentType: "application/x-www-form-urlencoded",
//				Path:        "file",
//			},
//			controller: &transaction.Standard[SimpleReq, SimpleRes]{
//				Tags:        []string{"example full"},
//				Description: "full",
//				Summary:     "full",
//				RequestT:     request.NewStructParseTagX[SimpleReq](http.MethodPut, "/path/{path}", body.NewStruct[SimpleReq]()),
//				ResponseT: &response.Struct[SimpleReq, SimpleRes]{
//					Bindable: definition.NewStructParseTagX[SimpleRes](201, body.NewStruct[SimpleRes]()),
//
//					HandleT: func(ctx context.Context, req SimpleReq) (SimpleRes, error) {
//
//						res := SimpleRes{
//							data:        req.data,
//							Query:       req.Query,
//							Path:        req.Path,
//							ContentType: req.ContentType,
//						}
//
//						return res, nil
//					},
//					Messages: []error{
//						&url.Error{},
//						&http.FullError{},
//					},
//				},
//			},
//		},
//		{
//			name:        "path not set",
//			status:      404,
//			requestPath: "/path",
//			requestBody: func() (io.Reader, string) {
//
//				data := url.Values{}
//				data.Set("title", "title")
//
//				return strings.NewReader(data.EncodeT()), "application/x-www-form-urlencoded"
//			},
//			responseError: map[string]any{},
//			controller: &transaction.Standard[SimpleReq, SimpleRes]{
//				Tags:        []string{"example full"},
//				Description: "full",
//				Summary:     "full",
//				RequestT:     request.NewStructParseTagX[SimpleReq](http.MethodPut, "/path/{path}", body.NewStruct[SimpleReq]()),
//				ResponseT: &response.Struct[SimpleReq, SimpleRes]{
//					Bindable: definition.NewStructParseTagX[SimpleRes](201, body.NewStruct[SimpleRes]()),
//
//					HandleT: func(ctx context.Context, req SimpleReq) (SimpleRes, error) {
//
//						res := SimpleRes{
//							data:        req.data,
//							Query:       req.Query,
//							Path:        req.Path,
//							ContentType: req.ContentType,
//						}
//
//						return res, nil
//					},
//					Messages: []error{
//						&url.Error{},
//						&http.FullError{},
//					},
//				},
//			},
//		},
//	}
//
//	for _, testCase := range Tests {
//
//		t.Run(testCase.name, func(t *testing.T) {
//
//			server, Router := createServer()
//
//			var data io.Reader
//			var contentType string
//			var query string
//
//			data, contentType = testCase.requestBody()
//
//			if testCase.requestQuery != nil {
//				query = "?" + testCase.requestQuery()
//			}
//
//			req := httptest.NewRequest(http.MethodPut, testCase.requestPath+query, data)
//			if len(contentType) > 0 {
//				req.Header.Set("Content-reflection", contentType)
//			}
//
//			rec := httptest.NewRecorder()
//
//			_, err := NewHandler(server, testCase.controller)
//			assert.NoError(t, err)
//
//			Router.ServeHTTP(rec, req)
//
//			assert.Equal(t, testCase.status, rec.Code)
//
//			if testCase.responseError == nil {
//
//				responseBody := &SimpleRes{}
//				assert.NoError(t, json.Unmarshal(rec.BodyT.Bytes(), responseBody))
//				assert.Equal(t, testCase.responseBody, responseBody)
//
//			} else {
//
//				ctype := rec.Result().Header.Get("content-type")
//
//				responseBody := map[string]interface{}{}
//				assert.NoError(t, json.Unmarshal(rec.BodyT.Bytes(), &responseBody))
//				assert.Equal(t, testCase.responseError, responseBody)
//				_ = ctype
//			}
//
//		})
//	}
//}
