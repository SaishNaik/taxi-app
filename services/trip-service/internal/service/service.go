package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/shared/types"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type service struct {
	repo domain.TripRepository
}

func NewService(repo domain.TripRepository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) Create(ctx context.Context, fare *domain.RideFareModel) (*domain.TripModel, error) {
	trip := &domain.TripModel{
		RideFare: fare,
		Status:   "Pending",
		UserID:   fare.UserID,
		ID:       primitive.NewObjectID(),
	}
	return s.repo.Create(ctx, trip)
}

func (s *service) GetRoute(ctx context.Context, pickup, destination *types.Coordinate) (*types.OsrmApiResponse, error) {
	url := fmt.Sprintf("http://router.project-osrm.org/route/v1/driving/%f,%f;%f,%f?overview=full&geometries=geojson", pickup.Longitude, pickup.Latitude, destination.Longitude, destination.Latitude)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("unable to get response from osrmapi: %v", err)
	}

	// req.Header.Set("Content-Type","application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36")
	client := &http.Client{}
	osrmResp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unable to get response from osrmapi: %v", err)
	}
	defer osrmResp.Body.Close()

	body, err := io.ReadAll(osrmResp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body from osrmapi: %v", err)
	}

	var resp *types.OsrmApiResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unable to unnmarshal response body from osrmapi: %v", err)
	}

	return resp, nil
}
