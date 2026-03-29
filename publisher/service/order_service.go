package service

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/rabbitmq/amqp091-go"
	"smart-ecommerce/order-publisher/model"
	"smart-ecommerce/order-publisher/rabbitmq"
)

const (
	ExchangeName = "ecommerce_exchange"
	ExchangeType = "topic"
)

type OrderService struct {
	mq *rabbitmq.RabbitMQ
}

func NewOrderService(mq *rabbitmq.RabbitMQ) *OrderService {
	return &OrderService{mq: mq}
}

func (s *OrderService) InitQueueTopology(ctx context.Context) error {
	ch, err := s.mq.Channel()
	if err != nil {
		return err
	}

	if err := ch.ExchangeDeclare(
		ExchangeName,
		ExchangeType,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return err
	}

	bindings := []struct {
		queue      string
		routingKey string
	}{
		{"payment_queue", "order.payment"},
		{"inventory_queue", "order.inventory"},
		{"shipping_queue", "order.shipping"},
	}

	for _, b := range bindings {
		_, err := ch.QueueDeclare(b.queue, true, false, false, false, nil)
		if err != nil {
			return err
		}
		if err := ch.QueueBind(b.queue, b.routingKey, ExchangeName, false, nil); err != nil {
			return err
		}
	}

	return nil
}

func (s *OrderService) PublishOrderTask(ctx context.Context, payload model.OrderPayload) error {
	if payload.OrderID == "" || payload.CustomerID == "" || payload.TaskType == "" {
		return errors.New("orderId, customerId, and taskType are required")
	}

	routingKey, ok := model.ValidTaskTypes[payload.TaskType]
	if !ok {
		return errors.New("invalid taskType; allowed: payment|inventory|shipping")
	}

	ch, err := s.mq.Channel()
	if err != nil {
		return err
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	// publish asynchronous: this service only sends message to queue and returns
	if err := ch.PublishWithContext(ctx,
		ExchangeName,
		routingKey,
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		}); err != nil {
		log.Printf("Failed to publish message: %v", err)
		return err
	}

	return nil
}
