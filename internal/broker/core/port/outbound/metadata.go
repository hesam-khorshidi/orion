package outbound

import (
	"context"
	"orion/internal/broker/core/domain/valueobject"
)

type Topic struct {
	Name           valueobject.TopicName
	PartitionCount int32
}

type MetadataService interface {
	GetTopic(ctx context.Context, name valueobject.TopicName) (Topic, error)
	ChoosePartition(ctx context.Context, topic valueobject.TopicName, explicit *valueobject.PartitionID, key []byte) (valueobject.PartitionID, error)
	ListPartitions(ctx context.Context, topic valueobject.TopicName) ([]valueobject.PartitionID, error)
}
