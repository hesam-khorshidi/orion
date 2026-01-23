package log

import (
	"context"
	"orion/internal/shared/core/port/inbound"
)

func (s *Service) Warn(ctx context.Context, msg string, fields ...inbound.Field) {
	ev := s.logger.Warn()
	applyContextFields(ctx, ev)
	applyFields(ev, fields)
	ev.Msg(msg)
}
