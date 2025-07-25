module github.com/aeralia/http_server

go 1.24

replace (
	github.com/aeralia/content_type v1.0.0 => ../content_type
	github.com/aeralia/conversion v1.0.0 => ../conversion
	github.com/aeralia/errors v1.0.0 => ../errors
	github.com/aeralia/factory v1.0.0 => ../factory
	github.com/aeralia/function v1.0.0 => ../function
	github.com/aeralia/i18n v1.0.0 => ../i18n
	github.com/aeralia/number v1.0.0 => ../number
	github.com/aeralia/reflection v1.0.0 => ../reflection
	github.com/aeralia/validator v1.0.0 => ../validator
	github.com/aeralia/value v1.0.0 => ../value
	github.com/aeralia/wrapper v1.0.0 => ../wrapper
)

require (
	github.com/aeralia/content_type v1.0.0
	github.com/aeralia/conversion v1.0.0
	github.com/aeralia/errors v1.0.0
	github.com/aeralia/factory v1.0.0
	github.com/aeralia/i18n v1.0.0
	github.com/aeralia/reflection v1.0.0
	github.com/aeralia/validator v1.0.0
	github.com/aeralia/value v1.0.0
	github.com/aeralia/wrapper v1.0.0
	github.com/amerium/form/v6 v6.0.3
	github.com/elnormous/contenttype v1.0.4
	github.com/goccy/go-json v0.10.5
	github.com/gookit/goutil v0.6.18
	github.com/samber/lo v1.50.0
	github.com/stretchr/testify v1.10.0
	github.com/tidwall/gjson v1.18.0
	golang.org/x/text v0.25.0
)

require (
	github.com/aeralia/function v1.0.0 // indirect
	github.com/aeralia/number v1.0.0 // indirect
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.1 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/mailru/easyjson v0.7.7 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	github.com/wk8/go-ordered-map/v2 v2.1.9-0.20240815153524-6ea36470d1bd // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
