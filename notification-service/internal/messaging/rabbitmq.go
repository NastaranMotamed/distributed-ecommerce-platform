package messaging

import (
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ struct {
	Conn     *amqp.Connection
	Channel  *amqp.Channel
	Exchange string
}

func NewRabbitMQ(url string, exchange string) (*RabbitMQ, error) {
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
			true,
			false,
			false,
			false,
			nil,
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

	return &RabbitMQ{
		Conn:     conn,
		Channel:  ch,
		Exchange: exchange,
	}, nil
}

func (r *RabbitMQ) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Conn != nil {
		r.Conn.Close()
	}
}

func (r *RabbitMQ) DeclareQueue(queueName string) (amqp.Queue, error) {
	return r.Channel.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
}

func (r *RabbitMQ) BindQueue(queueName string, routingKey string) error {
	return r.Channel.QueueBind(
		queueName,
		routingKey,
		r.Exchange,
		false,
		nil,
	)
}

func (r *RabbitMQ) Consume(queueName string) (<-chan amqp.Delivery, error) {
	return r.Channel.Consume(
		queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
}

func AckMessage(msg amqp.Delivery) error {
	return msg.Ack(false)
}

func NackMessage(msg amqp.Delivery) error {
	return msg.Nack(false, true)
}
