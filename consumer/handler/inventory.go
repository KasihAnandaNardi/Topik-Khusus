package handler

import (
	"log"
	"smart-ecommerce/fulfillment-consumer/model"
)

// ProcessInventory handles inventory updates for order events.
func ProcessInventory(event model.OrderEvent) error {
	// Simulasi check/update stok
	log.Printf("[Inventory] Updating inventory for order %s amount %.2f", event.OrderID, event.Total)
	// di implementasi real, panggil repos/database gudang
	log.Printf("[Inventory] Inventory updated successfully for order %s", event.OrderID)
	return nil
}
