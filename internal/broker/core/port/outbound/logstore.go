package outbound

import (
	"context"
	"orion/internal/broker/core/domain"
	"orion/internal/broker/core/domain/valueobject"
)

type LogStore interface {
	Append(ctx context.Context, pk valueobject.PartitionKey, records []domain.Record) (base valueobject.Offset, hwm valueobject.Offset, err error)
	Read(ctx context.Context, pk valueobject.PartitionKey, offset valueobject.Offset, maxBytes, maxRecords int32) (records []domain.Record, hwm valueobject.Offset, err error)
	HighWatermark(ctx context.Context, pk valueobject.PartitionKey) (valueobject.Offset, error)
}
