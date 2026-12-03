package core_http_types

import (
	"encoding/json"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type Nullable[T any] struct {
	domain.Nulladle[T]
}

func (n *Nullable[T]) UnmarshalJSON(b []byte) error {
	n.Set = true

	if string(b) == "null" {
		n.Value = nil

		return nil
	}

	var value T
	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}

	n.Value = &value

	return nil

}

func (n *Nullable[T]) ToDomain() domain.Nulladle[T] {
	return domain.Nulladle[T]{
		Value: n.Value,
		Set:   n.Set,
	}
}
