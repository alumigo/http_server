package io

type Output[Data any] interface {
	Output() Data
}

type Input[Data any] interface {
	Input(Data) error
}

type InOut[Data any] interface {
	Output[Data]
	Input[Data]
}
