package application

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"vehicle-service/internal/domain"
)

type VehicleUseCase struct {
	repo         domain.VehicleRepository
	salesBaseURL string
}

func (u *VehicleUseCase) CreateVehicle(ctx context.Context, v *domain.Vehicle) error {
	v.Status = domain.StatusAvailable
	if err := u.repo.Save(ctx, v); err != nil {
		return err
	}

	payload, _ := json.Marshal(v)
	req, _ := http.NewRequestWithContext(ctx, "POST", u.salesBaseURL+"/internal/sync-vehicle", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode >= 400 {
		// TODO: Criar fila (Dead Letter Queue) para casos de falha
		return err
	}
	defer resp.Body.Close()

	return nil
}