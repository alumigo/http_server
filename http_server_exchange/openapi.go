package http_server_exchange

type Openapi[Req any, Res any] struct {
	tags        []string
	summary     string
	description string
	Exchange[Req, Res]
}

func NewOpenapi[Req any, Res any](
	summary string,
	tags []string,
	description string,
	transaction Exchange[Req, Res],
) *Openapi[Req, Res] {
	return &Openapi[Req, Res]{
		tags:        tags,
		summary:     summary,
		description: description,
		Exchange:    transaction,
	}
}
