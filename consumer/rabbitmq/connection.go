package rabbitmq

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// RabbitMQ is a wrapper to manage connection and auto-reconnect.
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
			log.Printf("[RabbitMQ] connected to %s", r.uri)
			break
		}

		log.Printf("[RabbitMQ] connect failed: %v, retry in 3s", err)
		time.Sleep(3 * time.Second)
	}

	if r.conn == nil {
		return errors.New("failed to establish RabbitMQ connection")
	}

	r.conn.NotifyClose(r.closeErr)
	if r.channel, err = r.conn.Channel(); err != nil {
		return err
	}

	r.connected = true
	go r.watchReconnect(ctx)

	return nil
}

func (r *RabbitMQ) watchReconnect(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-r.closeErr:
			log.Printf("[RabbitMQ] connection closed: %v", err)
			r.disconnect()
			for {
				if ctx.Err() != nil {
					return
				}
				log.Println("[RabbitMQ] attempting reconnect")
				if e := r.Connect(ctx); e == nil {
					log.Println("[RabbitMQ] reconnected successfully")
					break
				}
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

func (r *RabbitMQ) Close() {
	r.disconnect()
}

func (r *RabbitMQ) Channel() (*amqp091.Channel, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()

	if !r.connected || r.channel == nil {
		return nil, errors.New("rabbitmq not connected")
	}
	return r.channel, nil
}
