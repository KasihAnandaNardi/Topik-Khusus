package model

type OrderEvent struct {
	OrderID    string  `json:"orderId"`
	CustomerID string  `json:"customerId"`
	TaskType   string  `json:"taskType"`
	Total      float64 `json:"total"`
	Address    string  `json:"address"`
}
