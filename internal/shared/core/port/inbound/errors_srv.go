package inbound

import (
	"context"
	sharederr "orion/internal/shared/errors"
)

type ErrorService interface {
	NewError(ctx context.Context, err error, kind sharederr.ErrorKind, source string) error
}
