module github.com/alumigo/http_server

go 1.27

replace (
	github.com/alumigo/chi => ../chi
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/function => ../function
	github.com/alumigo/http_binder => ../http_binder
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/i18n => ../i18n
	github.com/alumigo/number => ../number
	github.com/alumigo/openapi => ../openapi
	github.com/alumigo/schema => ../schema
	github.com/alumigo/sonic => ../sonic
	github.com/alumigo/strings => ../strings
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/alumigo/container v0.0.0-00010101000000-000000000000
	github.com/alumigo/content_type v1.0.0
	github.com/alumigo/conversion v1.0.0
	github.com/alumigo/errors v0.0.0-00010101000000-000000000000
	github.com/alumigo/function v1.0.0
	github.com/elnormous/contenttype v1.0.4
	github.com/goccy/go-json v0.10.5
	github.com/gookit/goutil v0.8.1
	github.com/samber/lo v1.53.0
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/alumigo/number v1.0.0 // indirect
	github.com/alumigo/types v0.0.0-00010101000000-000000000000 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/text v0.42.0 // indirect
)
