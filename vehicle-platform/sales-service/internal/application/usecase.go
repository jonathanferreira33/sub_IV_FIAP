package application

import (
	"context"
	"errors"
	"net/http"
	"sales-service/internal/domain"
	"time"

	"github.com/google/uuid"
)

type SalesUseCase struct {
	repo           domain.SaleRepository
	vehicleBaseURL string
}

func (u *SalesUseCase) InitiateSale(ctx context.Context, vehicleID, buyerCPF string) (*domain.Sale, error) {

	req, _ := http.NewRequestWithContext(ctx, "PUT", u.vehicleBaseURL+"/internal/vehicles/"+vehicleID+"/lock", nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil, errors.New("não foi possível reservar o veículo, ele pode estar vendido ou o serviço está indisponível")
	}
	defer resp.Body.Close()

	sale := &domain.Sale{
		ID:          uuid.New().String(),
		VehicleID:   vehicleID,
		BuyerCPF:    buyerCPF,
		PaymentCode: "PAY_" + uuid.New().String()[:8],
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	}

	if err := u.repo.Create(ctx, sale); err != nil {
		return nil, err
	}

	return sale, nil
}
