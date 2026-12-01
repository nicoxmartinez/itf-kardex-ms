package conect

import (
	"context"
	"fmt"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Envuelve una conexión
type RabbitConnection struct {
	Conn *amqp.Connection
}

// Establece y devuelve una conexión AMQP activa.
func ConnectRabbitMQ() (*RabbitConnection, error) {
	amqpURL := os.Getenv("RABBITMQ_URL")

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("error conectando a RabbitMQ (%s)", err)
	}

	return &RabbitConnection{Conn: conn}, nil
}

func (r *RabbitConnection) Close() error {
	if r == nil || r.Conn == nil {
		return nil
	}
	return r.Conn.Close()
}

// Abre un canal AMQP sobre la conexión activa.
func (r *RabbitConnection) OpenChannel() (*amqp.Channel, error) {
	if r == nil || r.Conn == nil {
		return nil, fmt.Errorf("la conexión a RabbitMQ es nula")
	}

	ch, err := r.Conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("error abriendo canal en RabbitMQ: %w", err)
	}

	return ch, nil
}

// Declara la cola y escucha mensajes bloqueando hasta que se cierre el canal.
func (r *RabbitConnection) Subscribe(destination string, handler func(err error, msg string)) error {
	if r == nil || r.Conn == nil {
		var err error
		r, err = ConnectRabbitMQ()
		if err != nil {
			return err
		}
	}

	channel, err := r.OpenChannel()
	if err != nil {
		return err
	}
	defer channel.Close()

	_, err = channel.QueueDeclare(
		destination,
		true,
		false, // mensaje fue procesado y lo elimina
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	msgs, err := channel.Consume(
		destination,
		"",
		true, // mensaje fue procesado y lo elimina
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for m := range msgs {
			handler(nil, string(m.Body))
		}
	}()

	<-done
	return nil
}

// Publish declara la cola si no existe y publica un mensaje en ella.
func (r *RabbitConnection) Publish(queueName string, body []byte, contentType string) error {
	if r == nil || r.Conn == nil {
		return fmt.Errorf("la conexión a RabbitMQ es nula")
	}

	ch, err := r.OpenChannel()
	if err != nil {
		return err
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(
		queueName,
		true,
		false, // mensaje fue procesado y lo elimina
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("error declarando cola %s: %w", queueName, err)
	}

	if contentType == "" {
		contentType = "application/xml"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = ch.PublishWithContext(
		ctx,
		"",        // exchange por defecto
		queueName, // routing key = nombre de la cola
		false,
		false,
		amqp.Publishing{
			ContentType:  contentType,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now().UTC(),
			Body:         body,
		},
	)
	if err != nil {
		return fmt.Errorf("error publicando en cola %s: %w", queueName, err)
	}

	return nil
}
