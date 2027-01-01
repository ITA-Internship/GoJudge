package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	DispatchQueueName   = "submissions.dispatch"
	DeadLetterQueueName = "submissions.dead"
	DeadLetterExchange  = "submissions.dlx"
)

func DeclareTopology(amqpURL string) error {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		if _, ok := errors.AsType[*url.Error](err); ok {
			return errors.New("rabbitmq dial: invalid AMQP URL")
		}
		return fmt.Errorf("rabbitmq dial: %w", err)
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("rabbitmq open channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err := ch.ExchangeDeclare(
		DeadLetterExchange,
		amqp.ExchangeFanout,
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,
	); err != nil {
		return fmt.Errorf("declare exchange %s: %w", DeadLetterExchange, err)
	}

	if _, err := ch.QueueDeclare(
		DeadLetterQueueName,
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,
	); err != nil {
		return fmt.Errorf("declare queue %s: %w", DeadLetterQueueName, err)
	}

	if err := ch.QueueBind(
		DeadLetterQueueName,
		"", // fanout ignores routing key
		DeadLetterExchange,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind queue %s to %s: %w", DeadLetterQueueName, DeadLetterExchange, err)
	}

	if _, err := ch.QueueDeclare(
		DispatchQueueName,
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		amqp.Table{
			"x-dead-letter-exchange": DeadLetterExchange,
		},
	); err != nil {
		return fmt.Errorf("declare queue %s: %w", DispatchQueueName, err)
	}

	return nil
}

func Ping(ctx context.Context, amqpURL string) error {
	conn, err := amqp.DialConfig(amqpURL, amqp.Config{
		Dial: func(network, addr string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	})
	if err != nil {
		if _, ok := errors.AsType[*url.Error](err); ok {
			return errors.New("rabbitmq ping: invalid AMQP URL")
		}
		return fmt.Errorf("rabbitmq ping: %w", err)
	}
	return conn.Close()
}
