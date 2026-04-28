package repository

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"
)

type InMemRepo struct {
	trips     map[string]*domain.TripModel
	ridefares map[string]*domain.RideFareModel
}

func NewInMemRepo() *InMemRepo {
	return &InMemRepo{
		trips: make(map[string]*domain.TripModel),
	}
}

func (imr *InMemRepo) Create(ctx context.Context, trip *domain.TripModel) (*domain.TripModel, error) {
	imr.trips[trip.ID.Hex()] = trip
	return trip, nil
}
