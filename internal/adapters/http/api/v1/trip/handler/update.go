package handler

import (
	"privezu-seirvice/internal/usecase/trip"
)

type updateUseCase interface {
	Update(dto *trip.UpdateDTO) error
}
