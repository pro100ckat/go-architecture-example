package trip_offer

import (
	"database/sql"
	"log"

	"privezu-seirvice/internal/entity"
)

func NewTripOffer(db *sql.DB) *TripOffer {
	if db == nil {
		// log.Fatal("db must not be nil")
	}

	return &TripOffer{db: db}
}

type TripOffer struct {
	db *sql.DB
}

func (s *TripOffer) Save(TripOffer *entity.TripOffer) error {
	if TripOffer == nil {
		log.Fatal("TripOffer must not be nil")
	}
	return nil
}

func (s *TripOffer) CreateTripOffer(TripOffer *entity.TripOffer) error {
	return nil
}

func (s *TripOffer) List() ([]entity.TripOffer, error) {
	return nil, nil
}
