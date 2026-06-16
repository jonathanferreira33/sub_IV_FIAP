package domain

import "context"

type SaleRepository interface {
	Create(ctx context.Context, s *Sale) error
	GetByPaymentCode(ctx context.Context, code string) (*Sale, error)
	UpdateStatus(ctx context.Context, id string, status string) error
}