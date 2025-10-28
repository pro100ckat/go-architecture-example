package postgres

import (
	"database/sql"
	"log"

	"privezu-seirvice/internal/entity"
)

func NewTrip(db *sql.DB) *Trip {
	if db == nil {
		// log.Fatal("db must not be nil")
	}

	return &Trip{db: db}
}

type Trip struct {
	db *sql.DB
}

func (s *Trip) Save(trip *entity.Trip) error {
	if trip == nil {
		log.Fatal("trip must not be nil")
	}
	return nil
}

func (s *Trip) CreateTrip(trip *entity.Trip) error {
	return nil
}

func (s *Trip) List() ([]entity.Trip, error) {
	return nil, nil
}
