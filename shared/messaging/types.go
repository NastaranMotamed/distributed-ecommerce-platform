package messaging

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Publisher defines the interface for publishing messages to RabbitMQ.
type Publisher interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
}

// Connection wraps RabbitMQ connection and channel management.
type Connection struct {
	Conn     *amqp.Connection
	Channel  *amqp.Channel
	Exchange string
}

// NewConnection creates a new RabbitMQ connection and channel.
func NewConnection(url, exchange string) (*Connection, error) {
	var (
		conn *amqp.Connection
		ch   *amqp.Channel
		err  error
	)

	for attempt := 1; attempt <= 10; attempt++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		if attempt == 10 {
			return nil, fmt.Errorf("connect to rabbitmq: %w", err)
		}
		time.Sleep(2 * time.Second)
	}

	for attempt := 1; attempt <= 10; attempt++ {
		ch, err = conn.Channel()
		if err == nil {
			break
		}
		if attempt == 10 {
			conn.Close()
			return nil, fmt.Errorf("open rabbitmq channel: %w", err)
		}
		time.Sleep(2 * time.Second)
	}

	for attempt := 1; attempt <= 10; attempt++ {
		err = ch.ExchangeDeclare(
			exchange,
			"topic",
			true,  // durable
			false, // auto-delete
			false, // internal
			false, // no-wait
			nil,   // args
		)
		if err == nil {
			break
		}
		if attempt == 10 {
			ch.Close()
			conn.Close()
			return nil, fmt.Errorf("declare rabbitmq exchange: %w", err)
		}
		time.Sleep(2 * time.Second)
	}

	return &Connection{
		Conn:     conn,
		Channel:  ch,
		Exchange: exchange,
	}, nil
}

// Close closes the RabbitMQ connection and channel.
func (c *Connection) Close() {
	if c.Channel != nil {
		c.Channel.Close()
	}
	if c.Conn != nil {
		c.Conn.Close()
	}
}

// DeclareQueue declares a durable queue.
func (c *Connection) DeclareQueue(queueName string) (amqp.Queue, error) {
	return c.Channel.QueueDeclare(
		queueName,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // args
	)
}

// BindQueue binds a queue to an exchange with a routing key.
func (c *Connection) BindQueue(queueName, routingKey string) error {
	return c.Channel.QueueBind(
		queueName,
		routingKey,
		c.Exchange,
		false, // no-wait
		nil,   // args
	)
}

// Consume returns a channel of message deliveries.
func (c *Connection) Consume(queueName string) (<-chan amqp.Delivery, error) {
	return c.Channel.Consume(
		queueName,
		"",    // consumer
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
}

// AckMessage acknowledges a delivery.
func AckMessage(delivery amqp.Delivery) error {
	return delivery.Ack(false)
}

// NackMessage requeues a delivery with nack.
func NackMessage(delivery amqp.Delivery) error {
	return delivery.Nack(false, true)
}

// RabbitMQPublisher implements the Publisher interface.
type RabbitMQPublisher struct {
	channel  *amqp.Channel
	exchange string
}

// NewPublisher creates a new RabbitMQ publisher.
func NewPublisher(ch *amqp.Channel, exchange string) Publisher {
	return &RabbitMQPublisher{
		channel:  ch,
		exchange: exchange,
	}
}

// Publish publishes a message to the exchange with the given routing key.
func (p *RabbitMQPublisher) Publish(ctx context.Context, routingKey string, body []byte) error {
	return p.channel.PublishWithContext(
		ctx,
		p.exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
