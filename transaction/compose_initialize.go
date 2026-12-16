package transaction

import "net/http"

type ComposeInitialize struct {
	initialize []func(*http.Request) error
}

func (this *ComposeInitialize) SetInitialize(initialize ...func(*http.Request) error) {

	this.initialize = initialize
}

func (this *ComposeInitialize) Initialize() []func(*http.Request) error {

	return this.initialize
}
