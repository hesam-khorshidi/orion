package inbound

import "context"

type Field struct {
	Key string
	Val any
}

type ctxKey struct{}

type ContextFields struct {
	Fields []Field
}

func F(key string, val any) Field { return Field{Key: key, Val: val} }

type LogService interface {
	Debug(ctx context.Context, msg string, fields ...Field)
	Info(ctx context.Context, msg string, fields ...Field)
	Warn(ctx context.Context, msg string, fields ...Field)
	Error(ctx context.Context, msg string, err error, fields ...Field)
	With(fields ...Field) LogService
}

func ContextWithFields(ctx context.Context, fields ...Field) context.Context {
	existing, _ := ctx.Value(ctxKey{}).(ContextFields)
	merged := make([]Field, 0, len(existing.Fields)+len(fields))
	merged = append(merged, existing.Fields...)
	merged = append(merged, fields...)
	return context.WithValue(ctx, ctxKey{}, ContextFields{Fields: merged})
}

func FieldsFromContext(ctx context.Context) []Field {
	v, ok := ctx.Value(ctxKey{}).(ContextFields)
	if !ok {
		return nil
	}
	return v.Fields
}

func CorrelationID(id uint32) Field { return F("correlation_id", id) }
func Topic(name string) Field       { return F("topic", name) }
func Partition(id int32) Field      { return F("partition", id) }
func Offset(off int64) Field        { return F("offset", off) }
func RemoteAddr(addr string) Field  { return F("remote_addr", addr) }
func ClientID(id string) Field      { return F("client_id", id) }
func Component(name string) Field   { return F("component", name) }
