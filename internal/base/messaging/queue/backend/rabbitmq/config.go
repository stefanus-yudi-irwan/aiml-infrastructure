package rabbitmq

import "fmt"

type Config struct {
	URL       string
	QueueName string

	Durable    bool
	AutoDelete bool
	Exclusive  bool

	PrefetchCount int

	// Determines whether failed messages are requeued.
	RequeueOnNack bool

	// Optional exchange configuration.
	Exchange   string
	RoutingKey string
}

func (q *Config) Validate() error {
	if q.URL == "" {
		return fmt.Errorf("URL is required")
	}
	if q.QueueName == "" {
		return fmt.Errorf("QueueName is required")
	}
	if q.PrefetchCount < 0 {
		return fmt.Errorf("PrefetchCount cannot be negative")
	}
	return nil
}
