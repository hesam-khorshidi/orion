package errors

import sharedinbound "orion/internal/shared/core/port/inbound"

var _ sharedinbound.ErrorService = (*Service)(nil)

type Service struct{}

func New() *Service {
	return &Service{}
}
