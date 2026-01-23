package log

import (
	"context"
	"io"
	"os"
	"time"

	"orion/internal/shared/core/port/inbound"

	"github.com/rs/zerolog"
)

var _ inbound.LogService = (*Service)(nil)

type Service struct {
	logger zerolog.Logger
}

type Config struct {
	Level      zerolog.Level
	Writer     io.Writer
	TimeFormat string
}

func New(cfg Config) *Service {
	w := cfg.Writer
	if w == nil {
		w = os.Stdout
	}

	if cfg.TimeFormat != "" {
		zerolog.TimeFieldFormat = cfg.TimeFormat
	} else {
		zerolog.TimeFieldFormat = time.RFC3339Nano
	}

	l := zerolog.New(w).Level(cfg.Level).With().Timestamp().Logger()
	return &Service{logger: l}
}

func (s *Service) With(fields ...inbound.Field) inbound.LogService {
	l := s.logger.With()
	for _, f := range fields {
		addField(&l, f)
	}
	return &Service{logger: l.Logger()}
}

func applyContextFields(ctx context.Context, ev *zerolog.Event) {
	if ctx == nil {
		return
	}
	for _, f := range inbound.FieldsFromContext(ctx) {
		addEventField(ev, f)
	}
}

func applyFields(ev *zerolog.Event, fields []inbound.Field) {
	for _, f := range fields {
		addEventField(ev, f)
	}
}

func addField(c *zerolog.Context, f inbound.Field) {
	c.Interface(f.Key, f.Val)
}

func addEventField(ev *zerolog.Event, f inbound.Field) {
	ev.Interface(f.Key, f.Val)
}
