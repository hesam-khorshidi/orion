package valueobject

type TopicName string
type PartitionID int32
type Offset int64

type PartitionKey struct {
	Topic     TopicName
	Partition PartitionID
}
