package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sales-service/internal/domain"
	"time"

	"github.com/google/uuid"
)

type SalesUseCase struct {
	vehicleRepo domain.VehicleRepository
	saleRepo    domain.SaleRepository
}

func NewSalesUseCase(vr domain.VehicleRepository, sr domain.SaleRepository) *SalesUseCase {
	return &SalesUseCase{
		vehicleRepo: vr,
		saleRepo:    sr,
	}
}

func (u *SalesUseCase) ListVehicles(ctx context.Context, status domain.VehicleStatus) ([]*domain.Vehicle, error) {
	return u.vehicleRepo.ListByStatus(ctx, status)
}

func (u *SalesUseCase) InitiateSale(ctx context.Context, vehicleID, buyerCPF string) (*domain.Sale, error) {
	vehicle, err := u.vehicleRepo.GetByID(ctx, vehicleID)
	if err != nil {
		return nil, err
	}

	if vehicle.Status != domain.StatusAvailable {
		return nil, domain.ErrVehicleNotAvailable
	}

	// Altera para reservado
	err = u.vehicleRepo.UpdateStatus(ctx, vehicle.ID, domain.StatusReserved)
	if err != nil {
		return nil, err
	}

	// Gera código de pagamento mockado
	bytes := make([]byte, 8)
	rand.Read(bytes)
	paymentCode := "pay_" + hex.EncodeToString(bytes)

	sale := &domain.Sale{
		ID:          uuid.New().String(),
		VehicleID:   vehicle.ID,
		BuyerCPF:    buyerCPF,
		PaymentCode: paymentCode,
		Status:      "PENDING",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = u.saleRepo.Create(ctx, sale)
	if err != nil {
		// Rollback do status do veículo omitido por simplicidade acadêmica
		return nil, err
	}

	return sale, nil
}

func (u *SalesUseCase) ProcessPaymentWebhook(ctx context.Context, paymentCode, paymentStatus string) error {
	sale, err := u.saleRepo.GetByPaymentCode(ctx, paymentCode)
	if err != nil {
		return err
	}

	if sale.Status != "PENDING" {
		return nil // Idempotência: já processado
	}

	if paymentStatus == "PAID" {
		err = u.saleRepo.UpdateStatus(ctx, sale.ID, "COMPLETED")
		if err == nil {
			err = u.vehicleRepo.UpdateStatus(ctx, sale.VehicleID, domain.StatusSold)
		}
	} else if paymentStatus == "CANCELED" {
		err = u.saleRepo.UpdateStatus(ctx, sale.ID, "CANCELED")
		if err == nil {
			err = u.vehicleRepo.UpdateStatus(ctx, sale.VehicleID, domain.StatusAvailable)
		}
	}

	return err
}