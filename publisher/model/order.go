package model

type OrderItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

// OrderPayload is the JSON structure accepted by POST /orders.
type OrderPayload struct {
	OrderID    string      `json:"orderId"`
	CustomerID string      `json:"customerId"`
	Items      []OrderItem `json:"items"`
	Total      float64     `json:"total"`
	TaskType   string      `json:"taskType"` // payment, inventory, shipping
	Address    string      `json:"address"`
}

// ValidTaskTypes allows mapping to routing keys.
var ValidTaskTypes = map[string]string{
	"payment":   "order.payment",
	"inventory": "order.inventory",
	"shipping":  "order.shipping",
}
