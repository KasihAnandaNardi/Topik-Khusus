package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"smart-ecommerce/order-publisher/model"
	"smart-ecommerce/order-publisher/service"
)

// OrderController handles HTTP requests for orders.
type OrderController struct {
	service *service.OrderService
}

func NewOrderController(srv *service.OrderService) *OrderController {
	return &OrderController{service: srv}
}

// HandleCreateOrder accepts POST /orders and triggers publisher service.
func (oc *OrderController) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var payload model.OrderPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON payload"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := oc.service.PublishOrderTask(ctx, payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"status": "accepted", "orderId": payload.OrderID})
}
