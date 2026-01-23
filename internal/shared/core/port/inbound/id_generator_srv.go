package inbound

import (
	"orion/internal/shared/core/domain/valueobject"
)

type IDGenerator interface {
	ID() valueobject.ID
}
