package result

type Result interface {
	Get(key string) any
}
