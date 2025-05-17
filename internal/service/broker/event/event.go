package event

import (
	"context"
)

type EventRevicer interface {
	Key() string
	Value() []byte
}

// Handler 自定义的处理方法 用于收到或者发送请求后的处理方式
type Handler func(context.Context, EventRevicer) error

type Receiver interface {
	Receive(ctx context.Context, handler Handler) error
	Close() error
}
