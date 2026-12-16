package iooption

import (
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
)

func ChainConsumer[A any](c Consumer[A]) Operator[A, function.Void] {
	return ChainIOK(io.FromConsumer(c))
}

func ChainFirstConsumer[A any](c Consumer[A]) Operator[A, A] {
	return ChainFirstIOK(io.FromConsumer(c))
}
