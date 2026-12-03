package domain

type Nulladle[T any] struct {
	Value *T
	Set   bool
}
