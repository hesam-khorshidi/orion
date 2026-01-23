package log

import (
	"context"
	"orion/internal/shared/core/port/inbound"
)

func (s *Service) Error(ctx context.Context, msg string, err error, fields ...inbound.Field) {
	ev := s.logger.Error()
	applyContextFields(ctx, ev)
	if err != nil {
		ev.Err(err)
	}
	applyFields(ev, fields)
	ev.Msg(msg)
}
