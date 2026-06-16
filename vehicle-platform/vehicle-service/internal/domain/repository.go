package domain

import "context"

type VehicleRepository interface {
	Save(ctx context.Context, v *Vehicle) error
	GetByID(ctx context.Context, id string) (*Vehicle, error)
	UpdateStatus(ctx context.Context, id string, status Status) error
	ListByStatus(ctx context.Context, status Status) ([]*Vehicle, error)
}
