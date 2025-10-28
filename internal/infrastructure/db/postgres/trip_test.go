package postgres

import (
	"testing"

	"privezu-seirvice/internal/entity"
)

func TestNewTrip(t *testing.T) {
	dbSQL := NewTrip(nil)
	if dbSQL == nil {
		t.Fatal("dbSQL is nil")
	}
}

func TestTrip_CreateTrip(t *testing.T) {
	dbSQL := NewTrip(nil)

	err := dbSQL.CreateTrip(&entity.Trip{})
	if err != nil {
		t.Error("err should be nil")
		return
	}
}

func TestTrip_Save(t *testing.T) {
	dbSQL := NewTrip(nil)

	err := dbSQL.Save(&entity.Trip{})
	if err != nil {
		t.Error("err should be nil")
		return
	}
}
