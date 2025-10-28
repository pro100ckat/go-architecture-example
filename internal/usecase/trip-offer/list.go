package tripoffer

import (
	"privezu-seirvice/internal/entity"
)

type repoList interface {
	List() ([]entity.TripOffer, error)
}

type ListUseCase struct {
	repo repoList
}

func NewListUseCase(repo repoList) *ListUseCase {
	return &ListUseCase{repo: repo}
}

func (s *ListUseCase) List() (ListDTO, error) {
	list, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	_ = list

	return []ListDTO{{}}, nil
}

type DTO struct{}

type ListDTO []ListDTO
