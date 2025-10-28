package trip

import (
	"privezu-seirvice/internal/entity"
)

type saveRepo interface {
	Save(trip *entity.Trip) error
}

type CreateUseCase struct {
	repo saveRepo
}

type CreateDTO struct {
}

func (s *CreateDTO) validate() error {
	return nil
}

func NewCreateUseCase(repo saveRepo) *CreateUseCase {
	return &CreateUseCase{repo: repo}
}

func (s *CreateUseCase) Create(tripDTO *CreateDTO) error {
	err := tripDTO.validate()
	if err != nil {
		return err
	}

	trip := &entity.Trip{}

	return s.repo.Save(trip)
}
