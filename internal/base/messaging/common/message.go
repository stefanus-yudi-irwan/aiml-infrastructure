package common

import "context"

type Message struct {
	ID          string
	Body        []byte
	ContentType string
	Headers     map[string]any

	// Backend-specific delivery information.
	Metadata map[string]any
}

type Handler func(ctx context.Context, msg Message) error
