package io

type StdInOut[Value any] struct {
	Value Value
}

func NewStdInOut[Value any](value Value) *StdInOut[Value] {
	return &StdInOut[Value]{Value: value}
}

func (receiver *StdInOut[Value]) Output() Value {
	return receiver.Value
}

func (receiver *StdInOut[Value]) Input(value Value) error {
	receiver.Value = value
	return nil
}

//func (receiver *InOut[Get]) New() *InOut[Get] {
//	return NewInOut(receiver.Get)
//}
