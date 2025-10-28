package entity

import (
	"errors"
)

var InvalidTripID = errors.New("trip ID is required")

type Trip struct {
	ID uint64
}

func (s *Trip) Validate() (err error) {
	if s.ID == 0 {
		return InvalidTripID
	}

	return
}
