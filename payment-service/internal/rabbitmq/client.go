package rabbitmq

import (
	"context"

	sharedMessaging "shared/messaging"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	Connection *sharedMessaging.Connection
	Publisher  sharedMessaging.Publisher
}

func NewClient(url string, exchange string) (*Client, error) {
	conn, err := sharedMessaging.NewConnection(url, exchange)
	if err != nil {
		return nil, err
	}

	return &Client{
		Connection: conn,
		Publisher:  sharedMessaging.NewPublisher(conn.Channel, exchange),
	}, nil
}

func (r *Client) Close() {
	if r.Connection != nil {
		r.Connection.Close()
	}
}

func (r *Client) DeclareQueue(queueName string) (amqp.Queue, error) {
	return r.Connection.DeclareQueue(queueName)
}

func (r *Client) BindQueue(queueName, routingKey string) error {
	return r.Connection.BindQueue(queueName, routingKey)
}

func (r *Client) Consume(queueName string) (<-chan amqp.Delivery, error) {
	return r.Connection.Consume(queueName)
}

func AckMessage(delivery amqp.Delivery) error {
	return sharedMessaging.AckMessage(delivery)
}

func NackMessage(delivery amqp.Delivery) error {
	return sharedMessaging.NackMessage(delivery)
}

func (r *Client) Publish(ctx context.Context, routingKey string, body []byte) error {
	return r.Publisher.Publish(ctx, routingKey, body)
}
