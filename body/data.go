package body

type Validatable interface {
	Validate() error
}
