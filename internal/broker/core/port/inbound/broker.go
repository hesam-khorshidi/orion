package inbound

import (
	"context"
	"orion/internal/broker/core/domain"
)

type BrokerService interface {
	Produce(ctx context.Context, cmd domain.ProduceCommand) (domain.ProduceResult, error)
	Fetch(ctx context.Context, q domain.FetchQuery) (domain.FetchResult, error)
	DescribeTopic(ctx context.Context, q domain.DescribeTopicQuery) (domain.DescribeTopicResult, error)
}
