package broker

import (
	"orion/internal/broker/core/port/inbound"
	sharedinbound "orion/internal/shared/core/port/inbound"
)

var _ inbound.BrokerService = (*Service)(nil)

type Service struct {
	logger *sharedinbound.LogService
}

func New(logService *sharedinbound.LogService) *Service {
	return &Service{logger: logService}
}
