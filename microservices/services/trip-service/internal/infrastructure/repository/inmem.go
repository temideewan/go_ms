package repository

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"
	"sync"
)

type inMemRepository struct {
	trips     map[string]*domain.TripModel
	rideFares map[string]*domain.RideFareModel

	sync.RWMutex
}

func NewInMemRepository() *inMemRepository {
	return &inMemRepository{
		trips:     make(map[string]*domain.TripModel),
		rideFares: make(map[string]*domain.RideFareModel),
	}
}

func (r *inMemRepository) CreateTrip(ctx context.Context, trip *domain.TripModel) (*domain.TripModel, error) {
	r.Lock()
	defer r.Unlock()
	r.trips[trip.ID.Hex()] = trip
	return trip, nil
}

func (r *inMemRepository) SaveRideFare(ctx context.Context, f *domain.RideFareModel) error {
	r.Lock()
	defer r.Unlock()
	r.rideFares[f.ID.Hex()] = f
	return nil
}
