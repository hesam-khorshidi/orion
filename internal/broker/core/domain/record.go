package domain

import "orion/internal/broker/core/domain/valueobject"

type Record struct {
	Offset    valueobject.Offset
	Timestamp int64
	Key       []byte
	Value     []byte
}

type ProduceCommand struct {
	Topic     valueobject.TopicName
	Partition *valueobject.PartitionID
	Key       []byte
	Records   []Record
}

type ProduceResult struct {
	Partition     valueobject.PartitionID
	BaseOffset    valueobject.Offset
	HighWatermark valueobject.Offset
	AppendedCount int32
}

type FetchQuery struct {
	Topic      valueobject.TopicName
	Partition  valueobject.PartitionID
	Offset     valueobject.Offset
	MaxBytes   int32
	MaxRecords int32
}

type FetchResult struct {
	HighWatermark valueobject.Offset
	Records       []Record
}

type DescribeTopicQuery struct {
	Topic valueobject.TopicName
}

type DescribeTopicResult struct {
	Topic      valueobject.TopicName
	Partitions []PartitionStatus
}

type PartitionStatus struct {
	Partition     valueobject.PartitionID
	HighWatermark valueobject.Offset
}
