package broker

import (
	"context"
	"orion/internal/broker/core/domain"
)

func (s *Service) Produce(ctx context.Context, produceCommand domain.ProduceCommand) (domain.ProduceResult, error) {
	//TODO implement me
	panic("implement me")
}
