package inbound

import (
	"weasel/internal/shared/core/domain/valueobject"
)

type IDGenerator interface {
	ID() valueobject.ID
}
