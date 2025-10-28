package tripoffer

import (
	"privezu-seirvice/internal/entity"
)

type saveRepo interface {
	Save(trip *entity.TripOffer) error
}

type CreateUseCase struct {
	repo saveRepo
}

// helper
// DTO валжиролвавться внутри пакерта usercase!
type CreateDTO struct {
	ID     uint64
	TripID uint64
	UserID uint64
}

func (s *CreateDTO) Validate() error {
	return nil
}

func NewCreateUseCase(repo saveRepo) *CreateUseCase {
	return &CreateUseCase{repo: repo}
}

func (s *CreateUseCase) Create(tripDTO *CreateDTO) error {
	err := tripDTO.Validate()
	if err != nil {
		return err
	}

	trip := &entity.TripOffer{ID: tripDTO.ID}

	return s.repo.Save(trip)
}
