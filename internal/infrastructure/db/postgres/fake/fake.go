package fake

import (
	"database/sql"
	"log"

	"privezu-seirvice/internal/entity"
)

func NewFakeTrip() *FakeTrip {
	return &FakeTrip{
		db: nil,
	}
}

type FakeTrip struct {
	db *sql.DB
}

func (s *FakeTrip) Save(trip *entity.Trip) error {
	if trip == nil {
		log.Fatal("entity must not be nil")
	}
	return nil
}

func (s *FakeTrip) List() ([]entity.Trip, error) {
	return nil, nil
}

func (s *FakeTrip) CreateTrip(_ *entity.Trip) error {
	return nil
}
