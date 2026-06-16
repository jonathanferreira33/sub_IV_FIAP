package domain

import "time"

type VehicleReplica struct {
	ID     string  `json:"id"`
	Price  float64 `json:"price"`
	Status string  `json:"status"`
}

type Sale struct {
	ID          string    `json:"id"`
	VehicleID   string    `json:"vehicle_id"`
	BuyerCPF    string    `json:"buyer_cpf"`
	PaymentCode string    `json:"payment_code"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}