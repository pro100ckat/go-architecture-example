package entity

type TripOffer struct {
	ID uint64
}

func (s *TripOffer) Validate() (err error) {
	if s.ID == 0 {
		return InvalidTripID
	}

	return
}
