package log

import (
	"context"
	"orion/internal/shared/core/port/inbound"
)

func (s *Service) Info(ctx context.Context, msg string, fields ...inbound.Field) {
	ev := s.logger.Info()
	applyContextFields(ctx, ev)
	applyFields(ev, fields)
	ev.Msg(msg)
}
