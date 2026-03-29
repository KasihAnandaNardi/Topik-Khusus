package rabbitmq

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// RabbitMQ wraps connection and channel with reconnect support.
type RabbitMQ struct {
	uri       string
	conn      *amqp091.Connection
	channel   *amqp091.Channel
	lock      sync.RWMutex
	closeErr  chan *amqp091.Error
	connected bool
}

func NewRabbitMQ(uri string) *RabbitMQ {
	return &RabbitMQ{uri: uri, closeErr: make(chan *amqp091.Error, 1)}
}

func (r *RabbitMQ) Connect(ctx context.Context) error {
	// prevent concurrent connect
	r.lock.Lock()
	defer r.lock.Unlock()

	if r.connected {
		return nil
	}

	var err error
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		r.conn, err = amqp091.Dial(r.uri)
		if err == nil {
			log.Printf("Connected to RabbitMQ: %s", r.uri)
			break
		}

		log.Printf("RabbitMQ connect failed: %v, retry in 3s", err)
		time.Sleep(3 * time.Second)
	}

	r.conn.NotifyClose(r.closeErr)

	r.channel, err = r.conn.Channel()
	if err != nil {
		return err
	}

	if err = r.channel.Confirm(false); err != nil {
		log.Printf("RabbitMQ channel confirm not supported: %v", err)
	}

	r.connected = true
	// Start background reconnect watcher
	go r.handleReconnect(ctx)

	return nil
}

func (r *RabbitMQ) handleReconnect(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-r.closeErr:
			log.Printf("RabbitMQ connection closed: %v", err)
			// mark disconnected and reconnect
			r.disconnect()
			for {
				if ctx.Err() != nil {
					return
				}
				if err := r.Connect(ctx); err == nil {
					log.Println("RabbitMQ reconnected")
					break
				}
				log.Println("Retrying RabbitMQ reconnect in 3s")
				time.Sleep(3 * time.Second)
			}
		}
	}
}

func (r *RabbitMQ) disconnect() {
	r.lock.Lock()
	defer r.lock.Unlock()

	if r.channel != nil {
		_ = r.channel.Close()
		r.channel = nil
	}
	if r.conn != nil {
		_ = r.conn.Close()
		r.conn = nil
	}
	r.connected = false
}

func (r *RabbitMQ) Channel() (*amqp091.Channel, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()

	if !r.connected || r.channel == nil {
		return nil, errors.New("rabbitmq not connected")
	}
	return r.channel, nil
}

func (r *RabbitMQ) Close() {
	r.disconnect()
}
