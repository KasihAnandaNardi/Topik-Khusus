package handler

import (
	"log"
	"smart-ecommerce/fulfillment-consumer/model"
)

// ProcessShipping handles shipping notification for order events.
func ProcessShipping(event model.OrderEvent) error {
	// Simulasi kirim notifikasi
	log.Printf("[Shipping] Sending shipping notification for order %s to address %s", event.OrderID, event.Address)
	// update status atau call external notification service
	log.Printf("[Shipping] Shipping notification sent for order %s", event.OrderID)
	return nil
}
