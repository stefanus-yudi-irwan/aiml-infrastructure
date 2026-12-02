package rabbitmq

import (
	"aiml-infrastructure/internal/base/messaging/common"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	amqp "github.com/rabbitmq/amqp091-go"
)

const deliveryMetadataKey = "rabbitmq_delivery"

var (
	ErrClosed          = errors.New("rabbitmq connection is closed")
	ErrInvalidDelivery = errors.New("invalid rabbitmq delivery metadata")
	ErrAlreadyConsumed = errors.New("rabbitmq queue is already consuming")
)

type ackState struct {
	delivery amqp.Delivery
	settled  atomic.Bool
}

type RabbitMQQueue struct {
	config Config

	connection       *amqp.Connection
	publisherChannel *amqp.Channel
	consumerChannel  *amqp.Channel

	publishMu sync.Mutex
	closeOnce sync.Once

	consuming atomic.Bool
	closed    atomic.Bool
}

func New(config Config) (*RabbitMQQueue, error) {
	connection, err := amqp.Dial(config.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	publisherChannel, err := connection.Channel()
	if err != nil {
		connection.Close()
		return nil, fmt.Errorf("failed to create publisher channel: %w", err)
	}

	consumerChannel, err := connection.Channel()
	if err != nil {
		publisherChannel.Close()
		connection.Close()
		return nil, fmt.Errorf("failed to create consumer channel: %w", err)
	}

	queue := &RabbitMQQueue{
		config:           config,
		connection:       connection,
		publisherChannel: publisherChannel,
		consumerChannel:  consumerChannel,
	}

	if err := queue.initialize(); err != nil {
		queue.Close()
		return nil, err
	}

	return queue, nil
}

func (r *RabbitMQQueue) initialize() error {
	_, err := r.consumerChannel.QueueDeclare(
		r.config.QueueName,
		r.config.Durable,
		r.config.AutoDelete,
		r.config.Exclusive,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	if r.config.Exchange != "" {
		err = r.publisherChannel.ExchangeDeclare(
			r.config.Exchange,
			amqp.ExchangeDirect,
			r.config.Durable,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("failed to declare exchange: %w", err)
		}

		routingKey := r.config.RoutingKey
		if routingKey == "" {
			routingKey = r.config.QueueName
		}

		err = r.consumerChannel.QueueBind(
			r.config.QueueName,
			routingKey,
			r.config.Exchange,
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("failed to bind queue: %w", err)
		}
	}

	if r.config.PrefetchCount > 0 {
		if err := r.consumerChannel.Qos(
			r.config.PrefetchCount,
			0,
			false,
		); err != nil {
			return fmt.Errorf("failed to configure QoS: %w", err)
		}
	}

	return nil
}

// Publish sends a persistent message to RabbitMQ.
func (r *RabbitMQQueue) Publish(ctx context.Context, msg common.Message) error {
	if r.closed.Load() {
		return ErrClosed
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	exchange := r.config.Exchange
	routingKey := r.config.RoutingKey

	if exchange == "" {
		routingKey = r.config.QueueName
	} else if routingKey == "" {
		routingKey = r.config.QueueName
	}

	headers := amqp.Table{}
	for key, value := range msg.Headers {
		headers[key] = value
	}

	r.publishMu.Lock()
	defer r.publishMu.Unlock()

	if r.closed.Load() {
		return ErrClosed
	}

	err := r.publisherChannel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			MessageId:    msg.ID,
			ContentType:  msg.ContentType,
			Headers:      headers,
			Body:         msg.Body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

// Consume receives messages using manual acknowledgment.
func (r *RabbitMQQueue) Consume(ctx context.Context, handler common.Handler) error {
	if r.closed.Load() {
		return ErrClosed
	}

	if !r.consuming.CompareAndSwap(false, true) {
		return ErrAlreadyConsumed
	}
	defer r.consuming.Store(false)

	const consumerTag = "aiml-infrastructure-consumer"

	deliveries, err := r.consumerChannel.Consume(
		r.config.QueueName,
		consumerTag,
		false, // autoAck
		false, // exclusive
		false, // noLocal
		false, // noWait
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to start consumer: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			// Stop receiving new deliveries.
			_ = r.consumerChannel.Cancel(
				consumerTag,
				false,
			)
			return ctx.Err()

		case delivery, ok := <-deliveries:
			if !ok {
				if r.closed.Load() {
					return ErrClosed
				}
				return errors.New("rabbitmq delivery channel closed")
			}

			message := common.Message{
				ID:          delivery.MessageId,
				Body:        delivery.Body,
				ContentType: delivery.ContentType,
				Headers:     make(map[string]any),
				Metadata: map[string]any{
					deliveryMetadataKey: &ackState{
						delivery: delivery,
					},
				},
			}

			for key, value := range delivery.Headers {
				message.Headers[key] = value
			}

			// Execute the application handler.
			handlerErr := handler(ctx, message)

			// Automatically settle messages unless the handler
			// has already called Ack or Nack explicitly.
			if handlerErr != nil {
				if err := r.Nack(ctx, message); err != nil {
					return fmt.Errorf(
						"handler failed: %v; nack failed: %w",
						handlerErr,
						err,
					)
				}
				continue
			}

			if err := r.Ack(ctx, message); err != nil {
				return fmt.Errorf("failed to acknowledge message: %w", err)
			}
		}
	}
}

// Ack acknowledges a successfully processed message.
func (r *RabbitMQQueue) Ack(ctx context.Context, msg common.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	state, err := r.getAckState(msg)
	if err != nil {
		return err
	}

	if !state.settled.CompareAndSwap(false, true) {
		return nil
	}

	if err := state.delivery.Ack(false); err != nil {
		state.settled.Store(false)
		return fmt.Errorf("rabbitmq ack failed: %w", err)
	}

	return nil
}

// Nack rejects a message and optionally requeues it.
func (r *RabbitMQQueue) Nack(ctx context.Context, msg common.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	state, err := r.getAckState(msg)
	if err != nil {
		return err
	}

	if !state.settled.CompareAndSwap(false, true) {
		return nil
	}

	if err := state.delivery.Nack(
		false,
		r.config.RequeueOnNack,
	); err != nil {
		state.settled.Store(false)
		return fmt.Errorf("rabbitmq nack failed: %w", err)
	}

	return nil
}

func (r *RabbitMQQueue) getAckState(msg common.Message) (*ackState, error) {
	value, ok := msg.Metadata[deliveryMetadataKey]
	if !ok {
		return nil, ErrInvalidDelivery
	}

	state, ok := value.(*ackState)
	if !ok || state == nil {
		return nil, ErrInvalidDelivery
	}

	return state, nil
}

// Close releases RabbitMQ resources.
func (r *RabbitMQQueue) Close() error {
	var closeErr error

	r.closeOnce.Do(func() {
		r.closed.Store(true)

		if r.consumerChannel != nil {
			if err := r.consumerChannel.Close(); err != nil {
				closeErr = errors.Join(closeErr, err)
			}
		}

		if r.publisherChannel != nil {
			if err := r.publisherChannel.Close(); err != nil {
				closeErr = errors.Join(closeErr, err)
			}
		}

		if r.connection != nil {
			if err := r.connection.Close(); err != nil {
				closeErr = errors.Join(closeErr, err)
			}
		}
	})

	return closeErr
}

// Compile-time interface verification.
var _ common.Queue = (*RabbitMQQueue)(nil)
