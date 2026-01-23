package infra

import (
	"orion/internal/shared/core/port/inbound"
	"orion/internal/shared/core/service/idgen"
)

type IDGeneratorConfig struct {
	NodeID int64
}

func NewIDGenerator(cfg IDGeneratorConfig) inbound.IDGenerator {
	return idgen.NewIDGenerator(cfg.NodeID)
}
