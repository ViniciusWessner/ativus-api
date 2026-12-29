package rabbitmq

import (
	"context"
	"encoding/json"

	"github.com/ViniciusWessner/ativus/internal/domain"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	conn *amqp.Connection
}

func New(url string) (*Publisher, error) {
	conn, err := amqp.Dial(url)

	if err != nil {
		return nil, err
	}

	return &Publisher{conn: conn}, nil
}

func (p *Publisher) Pub(ctx context.Context, routingKey string, asset domain.Asset) error {
    ch, err := p.conn.Channel()
    if err != nil {
        return err
    }
    defer ch.Close()

    err = ch.ExchangeDeclare(AssetsEventsExchange, "topic", true, false, false, false, nil)
    if err != nil {
        return err
    }

    body, err := json.Marshal(asset)
    if err != nil {
        return err
    }

    return ch.PublishWithContext(ctx, AssetsEventsExchange, routingKey, false, false, amqp.Publishing{
        ContentType: "application/json",
        Body:        body,
    })
}
