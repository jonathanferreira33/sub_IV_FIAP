package domain

type Status string

const (
	StatusAvailable Status = "AVAILABLE"
	StatusReserved  Status = "RESERVED"
	StatusSold      Status = "SOLD"
)

type Vehicle struct {
	ID     string  `json:"id"`
	Make   string  `json:"make"`
	Model  string  `json:"model"`
	Year   int     `json:"year"`
	Color  string  `json:"color"`
	Price  float64 `json:"price"`
	Status Status  `json:"status"`
}
