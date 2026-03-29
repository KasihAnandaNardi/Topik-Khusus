package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"smart-ecommerce/fulfillment-consumer/handler"
	"smart-ecommerce/fulfillment-consumer/model"
	"smart-ecommerce/fulfillment-consumer/rabbitmq"
)

const (
	ExchangeName = "ecommerce_exchange"
	ExchangeType = "topic"
)

func processDelivery(d amqp091.Delivery) {
	var event model.OrderEvent
	if err := json.Unmarshal(d.Body, &event); err != nil {
		log.Printf("[Consumer] invalid payload, nack: %v", err)
		_ = d.Nack(false, false)
		return
	}

	var err error
	switch d.RoutingKey {
	case "order.payment":
		err = handler.ProcessPayment(event)
	case "order.inventory":
		err = handler.ProcessInventory(event)
	case "order.shipping":
		err = handler.ProcessShipping(event)
	default:
		log.Printf("[Consumer] unsupported routing key %s", d.RoutingKey)
		_ = d.Nack(false, false)
		return
	}

	if err != nil {
		log.Printf("[Consumer] handler failed: %v", err)
		_ = d.Nack(false, true)
		return
	}

	_ = d.Ack(false)
	log.Printf("[Consumer] message processed and acked %s", d.RoutingKey)
}

func main() {
	rabbitURI := "amqp://guest:guest@localhost:5672/"
	mq := rabbitmq.NewRabbitMQ(rabbitURI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := mq.Connect(ctx); err != nil {
		log.Fatalf("[Consumer] cannot connect: %v", err)
	}
	defer mq.Close()

	ch, err := mq.Channel()
	if err != nil {
		log.Fatalf("[Consumer] channel error: %v", err)
	}

	if err := ch.ExchangeDeclare(ExchangeName, ExchangeType, true, false, false, false, nil); err != nil {
		log.Fatalf("[Consumer] exchange declare failed: %v", err)
	}

	queues := []struct {
		name       string
		routingKey string
	}{
		{"payment_queue", "order.payment"},
		{"inventory_queue", "order.inventory"},
		{"shipping_queue", "order.shipping"},
	}

	for _, q := range queues {
		_, err := ch.QueueDeclare(q.name, true, false, false, false, nil)
		if err != nil {
			log.Fatalf("[Consumer] queue declare failed: %v", err)
		}
		if err := ch.QueueBind(q.name, q.routingKey, ExchangeName, false, nil); err != nil {
			log.Fatalf("[Consumer] queue bind failed: %v", err)
		}

		msgs, err := ch.Consume(q.name, "", false, false, false, false, nil)
		if err != nil {
			log.Fatalf("[Consumer] consume failed: %v", err)
		}

		go func(msgs <-chan amqp091.Delivery) {
			for d := range msgs {
				processDelivery(d)
			}
		}(msgs)
	}

	log.Println("[Consumer] running and waiting for messages")
	for {
		select {
		case <-ctx.Done():
			log.Println("[Consumer] context done")
			return
		default:
			time.Sleep(1 * time.Second)
		}
	}
}
