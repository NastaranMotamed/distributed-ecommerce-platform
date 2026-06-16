package messaging

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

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

func RequeueMessage(ctx context.Context, msg amqp.Delivery) error {
	return msg.Nack(false, true)
}
