module github.com/alumigo/http_server

go 1.27

replace (
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/factory => ../factory
	github.com/alumigo/function => ../function
	github.com/alumigo/i18n => ../i18n
	github.com/alumigo/number => ../number
	github.com/alumigo/reflection => ../reflection
	github.com/alumigo/schema => ../schema
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/value => ../value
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
	github.com/gookit/goutil v0.7.1
	github.com/samber/lo v1.51.0
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/alumigo/number v1.0.0 // indirect
	github.com/alumigo/types v0.0.0-00010101000000-000000000000 // indirect
	github.com/alumigo/value v1.0.0 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/text v0.28.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
