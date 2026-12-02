package common

import "context"

type Queue interface {
	Publish(ctx context.Context, msg Message) error
	Consume(ctx context.Context, handler Handler) error
	Ack(ctx context.Context, msg Message) error
	Nack(ctx context.Context, msg Message) error
	Close() error
}

type PubSub interface {
	Publish(ctx context.Context, topic string, msg Message) error
	Subscribe(ctx context.Context, topic string, handler Handler) error
	Close() error
}

type Stream interface {
	Publish(ctx context.Context, topic string, msg Message) error
	Consume(ctx context.Context, topic string, handler Handler) error
	Commit(ctx context.Context) error
	Close() error
}

type Channel interface {
	Send(ctx context.Context, msg Message) error
	Receive(ctx context.Context) (Message, error)
	Close() error
}
