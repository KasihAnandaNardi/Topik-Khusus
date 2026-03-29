package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smart-ecommerce/order-publisher/controller"
	"smart-ecommerce/order-publisher/rabbitmq"
	"smart-ecommerce/order-publisher/service"
)

func main() {
	rabbitURI := os.Getenv("RABBITMQ_URI")
	if rabbitURI == "" {
		rabbitURI = "amqp://guest:guest@localhost:5672/"
	}

	mq := rabbitmq.NewRabbitMQ(rabbitURI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := mq.Connect(ctx); err != nil {
		log.Fatalf("cannot connect to RabbitMQ: %v", err)
	}
	defer mq.Close()

	orderService := service.NewOrderService(mq)
	if err := orderService.InitQueueTopology(ctx); err != nil {
		log.Fatalf("cannot initialize queue topology: %v", err)
	}

	orderController := controller.NewOrderController(orderService)

	http.HandleFunc("/orders", orderController.HandleCreateOrder)

	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Println("Order Publisher API ready on http://0.0.0.0:8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
}
