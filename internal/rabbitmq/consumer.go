package rabbitmq

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn *amqp.Connection
}

func NewConsumer(url string) (*Consumer, error) {
	conn, err := amqp.Dial(url)

	if err != nil {
		return nil, err
	}

	return &Consumer{conn: conn}, nil
}

func (c *Consumer) Consume(queue, routingKey string) (<-chan amqp.Delivery, error) {
    ch, err := c.conn.Channel()
    if err != nil {
        return nil, err
    }

    err = ch.ExchangeDeclare(AssetsEventsExchange, "topic", true, false, false, false, nil)
    if err != nil {
        return nil, err
    }

    q, err := ch.QueueDeclare(queue, true, false, false, false, nil)
    if err != nil {
        return nil, err
    }

    err = ch.QueueBind(q.Name, routingKey, AssetsEventsExchange, false, nil)
    if err != nil {
        return nil, err
    }

    return ch.Consume(q.Name, "", false, false, false, false, nil)
}