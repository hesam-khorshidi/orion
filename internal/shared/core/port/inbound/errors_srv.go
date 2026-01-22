package inbound

import (
	"context"
	sharederr "weasel/internal/shared/errors"
)

type ErrorService interface {
	NewError(ctx context.Context, err error, kind sharederr.ErrorKind, source string) error
}
