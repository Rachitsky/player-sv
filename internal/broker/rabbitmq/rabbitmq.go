package rabbitmq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/teambee/player-sv/internal/broker"
)

type Rabbit struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func New(url string) (*Rabbit, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &Rabbit{conn: conn, ch: ch}, nil
}

func (r *Rabbit) Produce(ctx context.Context, exchange string, msg broker.Message) error {
	return r.ch.PublishWithContext(ctx, exchange, "", false, false, amqp.Publishing{Body: msg.Value})
}

func (r *Rabbit) Consume(ctx context.Context, queue, _ string, handle func(broker.Message) error) error {
	deliveries, err := r.ch.Consume(queue, "", true, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d := <-deliveries:
			_ = handle(broker.Message{Value: d.Body})
		}
	}
}

func (r *Rabbit) Close() error {
	if r.ch != nil {
		_ = r.ch.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}
