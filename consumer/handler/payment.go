package handler

import (
	"log"
	"smart-ecommerce/fulfillment-consumer/model"
)

// ProcessPayment handles payment verification logic in a modular way.
func ProcessPayment(event model.OrderEvent) error {
	// Simulasi process
	log.Printf("[Payment] Verifying payment for order %s customer %s amount %.2f", event.OrderID, event.CustomerID, event.Total)
	// di dunia nyata, panggil gateway pembayaran & update status
	log.Printf("[Payment] Payment verified successfully for order %s", event.OrderID)
	return nil
}
